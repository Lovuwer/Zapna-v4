# V2-032 Production Readiness Reviewer Packet

Generated: 2026-07-09T03:19:11.606Z
Commit SHA: ce02a49bd83f9f094942c0a1dcb19b3b8073ef4f
Evidence Checkout: commit_sha=ce02a49bd83f9f094942c0a1dcb19b3b8073ef4f dirty=true dirty_paths_sha256=sha256:e25cba575aea160d8f6c2d23acf48f3b76a4e5a03655525a44176ffc5e1cb422 dirty_tree_sha256=sha256:71b43c2ca98af9d4e8ccebcf115ea10517c9a552f74b2b83cb74a6c8dab7633d dirty_path_count=82

## Implemented Scope

- V2-032 source-truth guardrail evidence for external-system-of-record mode only.
- Source truth guardrail runtime evaluates upload, parse, map, approve, apply, publish, order, support diagnostics, repair, pause, and forbidden-scope boundaries.
- source_truth.guardrail_checks.enabled, source_truth.import_emergency_pause, and source_truth.diagnostics.enabled are the canonical V2-032 flags.
- Legacy byo_erp.* feature flags are not active V2-032 runtime guardrails.
- checkout/order creation uses V2-024 published records only.
- V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval.
- Emergency pause blocks unsafe new upload/import/map/approve/apply/order assertions while preserving existing published reads, audit/event history, support diagnostics where case-bound, and repair paths.
- Detailed forbidden-scope exclusions are carried by the checklist artifact; the implementation keeps those excluded runtime and storage-readiness surfaces absent from active behavior.

## Source Inputs

- Plan index: docs/plans/V2-032/V2-032-00-plan-index.md
- Slice plans: docs/plans/V2-032/V2-032-01-guardrail-registry-and-spec-lint.md through docs/plans/V2-032/V2-032-07-production-readiness-review.md
- Primary spec: docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md
- Guardrail registry: specs/_feature_flag_registry.md
- Readiness tooling: scripts/repo/production-readiness-pack.ts, scripts/repo/production-readiness-gate.ts, scripts/repo/production-readiness-evidence.ts

## Key Artifacts

- Source-truth runtime and tests: services/core/internal/sourcetruth
- Assertion route and diagnostics wiring: services/core/internal/httpserver, services/core/internal/api
- Guardrail event store migration/query: services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql, services/core/internal/db/queries/v2_032_source_truth_guardrails.sql
- Source-truth gate outputs: docs/release/production-readiness/v2-032/evidence/source-truth-guardrail.json, docs/release/production-readiness/v2-032/evidence/source-truth-flow.json, docs/release/production-readiness/v2-032/evidence/source-truth-forbidden-scope.json
- API, DB, observability, and security outputs: docs/release/production-readiness/v2-032/evidence/db-migration-check.json, docs/release/production-readiness/v2-032/evidence/api-lint.json, docs/release/production-readiness/v2-032/evidence/api-check-drift.json, docs/release/production-readiness/v2-032/evidence/api-compat.json, docs/release/production-readiness/v2-032/evidence/observability-gate.json, docs/release/production-readiness/v2-032/evidence/security-gate.json
- Forbidden-scope checklist: docs/release/production-readiness/v2-032/forbidden-scope-checklist.md
- Rollback drill: docs/release/production-readiness/v2-032/rollback-drill.md
- Independent reviewer verdict: docs/release/production-readiness/v2-032/reviewer-verdict.md

## Git Status

```text
## codex/v2-032-01-guardrail-registry
 M docs/plans/V2-032/V2-032-00-plan-index.md
 M docs/plans/V2-032/V2-032-01-guardrail-registry-and-spec-lint.md
 M docs/plans/V2-032/V2-032-02-source-truth-assertion-runtime.md
 M docs/plans/V2-032/V2-032-03-guardrail-event-store.md
 M docs/plans/V2-032/V2-032-04-import-publish-checkout-authority-tests.md
 M docs/plans/V2-032/V2-032-05-emergency-pause-and-diagnostics.md
 M docs/plans/V2-032/V2-032-06-forbidden-scope-negative-evidence.md
 M docs/plans/V2-032/V2-032-07-production-readiness-review.md
 M package.json
 M packages/api-client-ts/openapi-client-manifest.json
 M packages/api-client-ts/src/generated/core.ts
 M packages/api-contracts/openapi/core.v1.json
 M packages/api-contracts/openapi/storefront-api.v1.openapi.json
 M scripts/repo/api-gate.test.mjs
 M scripts/repo/api-gate.ts
 M scripts/repo/db-gate.test.mjs
 M scripts/repo/db-gate.ts
 M scripts/repo/observability-gate.test.mjs
 M scripts/repo/observability-gate.ts
 M scripts/repo/production-readiness-evidence.ts
 M scripts/repo/production-readiness-gate.ts
 M scripts/repo/production-readiness-pack.ts
 M scripts/repo/production-readiness.test.mjs
 M services/core/cmd/core/main.go
 M services/core/cmd/core/main_test.go
 M services/core/config/api_rate_limit_policy.v1.json
 M services/core/internal/api/openapi.go
 M services/core/internal/api/openapi_test.go
 M services/core/internal/api/problem.go
 M services/core/internal/api/problem_test.go
 M services/core/internal/api/route_record.go
 M services/core/internal/api/route_record_test.go
 M services/core/internal/apiversioning/namespace.go
 M services/core/internal/apiversioning/namespace_test.go
 M services/core/internal/apiversioning/route_scan.go
 M services/core/internal/apiversioning/route_scan_test.go
 M services/core/internal/authz/capability.go
 M services/core/internal/authz/object_predicate.go
 M services/core/internal/authz/object_predicate_test.go
 A services/core/internal/db/queries_v2_032.go
 M services/core/internal/httpserver/route_authorization.go
 M services/core/internal/httpserver/server.go
 M services/core/internal/httpserver/server_test.go
 M services/core/internal/observability/metrics.go
 M services/core/internal/observability/storefront_runtime.go
 M services/core/internal/ratelimit/ratelimit_test.go
 M services/core/sqlc.yaml
 M specs/_feature_flag_registry.md
 M tools/gate-runner/src/static-gate-cli.mjs
?? .gitleaksignore
?? docs/release/production-readiness/v2-032/
?? scripts/repo/fixtures/
?? scripts/repo/source-truth-flow-gate.test.mjs
?? scripts/repo/source-truth-flow-gate.ts
?? scripts/repo/source-truth-forbidden-scope-gate.test.mjs
?? scripts/repo/source-truth-forbidden-scope-gate.ts
?? scripts/repo/source-truth-guardrail-gate.test.mjs
?? scripts/repo/source-truth-guardrail-gate.ts
?? services/core/internal/db/queries/v2_032_source_truth_guardrails.sql
?? services/core/internal/sourcetruth/
?? services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql
?? tools/gate-runner/src/static-gate.test.mjs
```

## V2-032 Changed Files

```text
docs/release/production-readiness/v2-032/evidence/api-check-drift.json
docs/release/production-readiness/v2-032/evidence/api-compat.json
docs/release/production-readiness/v2-032/evidence/api-lint.json
docs/release/production-readiness/v2-032/evidence/db-migration-check.json
docs/release/production-readiness/v2-032/evidence/observability-gate.json
docs/release/production-readiness/v2-032/evidence/security-gate.json
docs/release/production-readiness/v2-032/evidence/source-truth-flow.json
docs/release/production-readiness/v2-032/evidence/source-truth-forbidden-scope.json
docs/release/production-readiness/v2-032/evidence/source-truth-guardrail.json
docs/release/production-readiness/v2-032/evidence/verification-commands.json
docs/release/production-readiness/v2-032/forbidden-scope-checklist.md
docs/release/production-readiness/v2-032/reviewer-packet.md
docs/release/production-readiness/v2-032/reviewer-verdict.md
docs/release/production-readiness/v2-032/reviews/v2-032-07-review-loop-findings.md
docs/release/production-readiness/v2-032/reviews/v2-032-review-findings-backlog.md
docs/release/production-readiness/v2-032/rollback-drill.md
scripts/repo/fixtures/v2-032/checkout-from-published.valid.json
scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json
scripts/repo/fixtures/v2-032/deferred-phase2-reference.valid.md
scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md
scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md
scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md
scripts/repo/fixtures/v2-032/phase1-authority.valid.md
scripts/repo/fixtures/v2-032/source-truth-observability.prom
scripts/repo/source-truth-flow-gate.test.mjs
scripts/repo/source-truth-flow-gate.ts
scripts/repo/source-truth-forbidden-scope-gate.test.mjs
scripts/repo/source-truth-forbidden-scope-gate.ts
scripts/repo/source-truth-guardrail-gate.test.mjs
scripts/repo/source-truth-guardrail-gate.ts
services/core/internal/db/queries/v2_032_source_truth_guardrails.sql
services/core/internal/sourcetruth/authority_matrix_test.go
services/core/internal/sourcetruth/check.go
services/core/internal/sourcetruth/check_test.go
services/core/internal/sourcetruth/diagnostics.go
services/core/internal/sourcetruth/diagnostics_test.go
services/core/internal/sourcetruth/fixtures/authority_matrix.json
services/core/internal/sourcetruth/handlers.go
services/core/internal/sourcetruth/handlers_test.go
services/core/internal/sourcetruth/pause.go
services/core/internal/sourcetruth/pause_test.go
services/core/internal/sourcetruth/registry.go
services/core/internal/sourcetruth/registry_test.go
services/core/internal/sourcetruth/store.go
services/core/internal/sourcetruth/store_integration_test.go
services/core/internal/sourcetruth/store_test.go
services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql
tools/gate-runner/src/static-gate.test.mjs
docs/plans/V2-032/V2-032-00-plan-index.md
docs/plans/V2-032/V2-032-01-guardrail-registry-and-spec-lint.md
docs/plans/V2-032/V2-032-02-source-truth-assertion-runtime.md
docs/plans/V2-032/V2-032-03-guardrail-event-store.md
docs/plans/V2-032/V2-032-04-import-publish-checkout-authority-tests.md
docs/plans/V2-032/V2-032-05-emergency-pause-and-diagnostics.md
docs/plans/V2-032/V2-032-06-forbidden-scope-negative-evidence.md
docs/plans/V2-032/V2-032-07-production-readiness-review.md
package.json
packages/api-client-ts/openapi-client-manifest.json
packages/api-client-ts/src/generated/core.ts
packages/api-contracts/openapi/core.v1.json
packages/api-contracts/openapi/storefront-api.v1.openapi.json
scripts/repo/api-gate.test.mjs
scripts/repo/api-gate.ts
scripts/repo/db-gate.test.mjs
scripts/repo/db-gate.ts
scripts/repo/observability-gate.test.mjs
scripts/repo/observability-gate.ts
scripts/repo/production-readiness-evidence.ts
scripts/repo/production-readiness-gate.ts
scripts/repo/production-readiness-pack.ts
scripts/repo/production-readiness.test.mjs
services/core/cmd/core/main.go
services/core/cmd/core/main_test.go
services/core/internal/api/openapi.go
services/core/internal/api/openapi_test.go
services/core/internal/api/problem.go
services/core/internal/api/problem_test.go
services/core/internal/api/route_record.go
services/core/internal/api/route_record_test.go
services/core/internal/authz/capability.go
services/core/internal/authz/object_predicate.go
services/core/internal/authz/object_predicate_test.go
services/core/internal/db/queries_v2_032.go
services/core/internal/httpserver/route_authorization.go
services/core/internal/httpserver/server.go
services/core/internal/httpserver/server_test.go
services/core/internal/observability/metrics.go
services/core/internal/observability/storefront_runtime.go
services/core/sqlc.yaml
specs/_feature_flag_registry.md
tools/gate-runner/src/static-gate-cli.mjs
```

## V2-032 Diff Stat

```text
docs/plans/V2-032/V2-032-00-plan-index.md          |   14 +-
 .../V2-032-01-guardrail-registry-and-spec-lint.md  |   38 +-
 .../V2-032-02-source-truth-assertion-runtime.md    |   56 +-
 .../V2-032/V2-032-03-guardrail-event-store.md      |   71 +-
 ...2-04-import-publish-checkout-authority-tests.md |   67 +-
 .../V2-032-05-emergency-pause-and-diagnostics.md   |   91 +-
 .../V2-032-06-forbidden-scope-negative-evidence.md |   49 +-
 .../V2-032-07-production-readiness-review.md       |   40 +-
 package.json                                       |    3 +
 .../api-client-ts/openapi-client-manifest.json     |    8 +-
 packages/api-client-ts/src/generated/core.ts       |  682 +++++++++++-
 packages/api-contracts/openapi/core.v1.json        | 1131 +++++++++++++++++++-
 .../openapi/storefront-api.v1.openapi.json         | 1131 +++++++++++++++++++-
 scripts/repo/api-gate.test.mjs                     |    7 +
 scripts/repo/api-gate.ts                           |    9 +
 scripts/repo/db-gate.test.mjs                      | 1038 ++++++++++++++++++
 scripts/repo/db-gate.ts                            |  470 +++++++-
 scripts/repo/observability-gate.test.mjs           |   34 +
 scripts/repo/observability-gate.ts                 |   73 ++
 scripts/repo/production-readiness-evidence.ts      |   21 +-
 scripts/repo/production-readiness-gate.ts          |  442 +++++++-
 scripts/repo/production-readiness-pack.ts          |  174 ++-
 scripts/repo/production-readiness.test.mjs         |  379 +++++++
 services/core/cmd/core/main.go                     |  281 +++--
 services/core/cmd/core/main_test.go                |  305 ++++++
 services/core/internal/api/openapi.go              |  256 ++++-
 services/core/internal/api/openapi_test.go         |  200 +++-
 services/core/internal/api/problem.go              |    1 +
 services/core/internal/api/problem_test.go         |    1 +
 services/core/internal/api/route_record.go         |   75 ++
 services/core/internal/api/route_record_test.go    |   60 ++
 services/core/internal/authz/capability.go         |    1 +
 services/core/internal/authz/object_predicate.go   |   15 +-
 .../core/internal/authz/object_predicate_test.go   |   36 +
 services/core/internal/db/queries_v2_032.go        |  172 +++
 .../internal/httpserver/route_authorization.go     |   27 +-
 services/core/internal/httpserver/server.go        |  165 ++-
 services/core/internal/httpserver/server_test.go   |  555 +++++++++-
 services/core/internal/observability/metrics.go    |    4 +
 .../internal/observability/storefront_runtime.go   |    4 +
 services/core/sqlc.yaml                            |    1 +
 specs/_feature_flag_registry.md                    |   13 +-
 tools/gate-runner/src/static-gate-cli.mjs          |  140 ++-
 43 files changed, 7920 insertions(+), 420 deletions(-)
```

## Verification Command Evidence

Evidence ledger: docs/release/production-readiness/v2-032/evidence/verification-commands.json

| Command | Exit | Result | Summary | Artifacts |
| --- | ---: | --- | --- | --- |
| `Push-Location services/core; go test ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | passed | go test ./internal/sourcetruth exited 0; failed=0. | none |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json` | 0 | passed | source-truth guardrail gate exited 0; passed=505; failed=0. | docs/release/production-readiness/v2-032/evidence/source-truth-guardrail.json |
| `corepack pnpm source-truth:flow -- --spec V2-032 --report json` | 0 | passed | source-truth flow gate exited 0; passed=23; failed=0. | docs/release/production-readiness/v2-032/evidence/source-truth-flow.json |
| `corepack pnpm source-truth:forbidden-scope -- --spec V2-032 --report json` | 0 | passed | source-truth forbidden-scope gate exited 0; passed=322; failed=0. | docs/release/production-readiness/v2-032/evidence/source-truth-forbidden-scope.json |
| `corepack pnpm db:migration:check --report json --spec V2-032` | 0 | passed | DB migration gate exited 0; passed=48; failed=0. | docs/release/production-readiness/v2-032/evidence/db-migration-check.json |
| `corepack pnpm repo:spec` | 0 | passed | repo:spec exited 0; failed=0. | none |
| `corepack pnpm flags:contract` | 0 | passed | flags:contract exited 0; failed=0. | none |
| `corepack pnpm api:lint --report json --spec V2-032` | 0 | passed | API lint gate exited 0; passed=882; failed=0. | docs/release/production-readiness/v2-032/evidence/api-lint.json |
| `corepack pnpm api:check-drift --report json --spec V2-032` | 0 | passed | API drift gate exited 0; passed=5; failed=0. | docs/release/production-readiness/v2-032/evidence/api-check-drift.json |
| `corepack pnpm api:compat --report json --spec V2-032` | 0 | passed | API compatibility gate exited 0; passed=2; failed=0. | docs/release/production-readiness/v2-032/evidence/api-compat.json |
| `corepack pnpm repo:observability -- --spec V2-032 --report json` | 0 | passed | observability gate exited 0; passed=5; failed=0. | docs/release/production-readiness/v2-032/evidence/observability-gate.json |
| `corepack pnpm repo:security -- --spec V2-032 --report json` | 0 | passed | security gate exited 0; passed=35; failed=0. | docs/release/production-readiness/v2-032/evidence/security-gate.json |
| `corepack pnpm repo:production-ready:test` | 0 | passed | repo:production-ready:test exited 0; failed=0. | none |

## Review Focus

- Verify source_truth.guardrail_checks.enabled blocks unsafe source-truth assertions and cannot be replaced by legacy byo_erp.* flags.
- Verify source_truth.import_emergency_pause blocks new unsafe actions while published reads, audit history, support diagnostics, and repair flows remain available within their scoped contracts.
- Verify source_truth.diagnostics.enabled only exposes case-bound, masked diagnostic summaries and never sensitive operational, customer, payment, credential, object-locator, or support-note content.
- Verify checkout/order creation uses V2-024 published records only and cannot read upload files, staged rows, AI suggestions, POS files, search projections, caches, or support diagnostics as checkout authority.
- Verify V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval.
- Verify guardrail events are persisted to source_truth_guardrail_event with evidence references and remain available for support/repair after rollback.
- Verify the forbidden-scope checklist remains the detailed negative-evidence source and that no excluded implementation surface is active.
- Verify reviewer-packet, rollback-drill, forbidden-scope checklist, gate outputs, and verification ledger are scrubbed of secrets and PII.

## Required Independent Reviewer Prompt

The independent reviewer must record the verdict in docs/release/production-readiness/v2-032/reviewer-verdict.md and return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Conditional approval is BLOCK_NOT_PRODUCTION_READY.

- Full V2-032 source-truth guardrail scope, all evidence files, and no conditional approval.
- Security/privacy coverage: readiness evidence contains no sensitive operational, customer, payment, credential, object-locator, or support-note content.
- SRE/release coverage: source_truth.* flags, emergency pause, rollback drill, diagnostics disablement, event preservation, observability evidence, and security gate output.
- API/generated-client coverage: assertion and diagnostics route contracts, OpenAPI drift/compatibility evidence, generated-client route authority boundaries, and no route namespace drift.
- Catalog/checkout coverage: V2-024 published records are the only checkout/order authority and V2-025 approval is required before any V2-029/V2-033/V2-035 upstream source can publish.

Reviewer instruction: Your only requirement is production readiness for the declared V2-032 scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-032 remains production-enable gated until docs/release/production-readiness/v2-032/reviewer-verdict.md contains an independent APPROVE_PRODUCTION_READY verdict and the production-readiness gate approves all V2-032 evidence.
