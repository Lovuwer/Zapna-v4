# V2-024 Production Readiness Reviewer Packet

Commit SHA: 95c0aede39ff8b75d01e67f6de1a02923be8858b
Evidence Checkout: commit_sha=95c0aede39ff8b75d01e67f6de1a02923be8858b dirty=true dirty_paths_sha256=sha256:667a168af213ea9df2cf3e87f9f5f095786b6255982ffbf354e8b9b2194d81fa dirty_tree_sha256=sha256:3d78eb5873c6002af61d265c1bb85d0dcfed1955d34f1aebc8452044a3bf097a dirty_path_count=27

## Declared Scope

- Phase 1 one-store canonical catalog contract and evidence only: published read, approved publish, checkout snapshot, and operator visibility routes.
- Owning foundations: V2-004 tenant/RLS/idempotency/audit controls, V2-026 capability enforcement, and V2-050 route and generated-client tooling.
- The checkout authority remains Zapna published V2-024 records only. Uploads, staged rows, AI suggestions, POS files, search projections, and client caches are not authority.

## Explicitly Out Of Scope

- Global catalog or dedup platform, V2-048 rollout/experiment dependencies, live POS/ERP, local agent, Frappe/ERPNext/POSNext, Tally, ODBC, search authority, AI direct publish, order lifecycle, payments, picker/rider assignment, route optimization, and automatic reconciliation.

## Default-Off Safe Disable

- catalog.published_reads.enabled, catalog.publish_apply.enabled, catalog.ordering.enabled, catalog.operator_visibility.enabled, and catalog.emergency_pause_new_orders remain default-off contract guards.
- Incident rollback disables catalog mutation/snapshot guards, preserves published records and catalog_publish_ledger, and blocks new publish, snapshot, and visibility mutations while repair evidence is collected.

## Required Fixture Evidence

- Publish, ledger, repair, and rollback smoke: services/core/internal/catalog/publish_test.go
- Checkout snapshot rejection and authoritative-record fixtures: services/core/internal/catalog/snapshot_test.go
- Operator visibility action, capability, idempotency, and audit fixtures: services/core/internal/catalog/visibility_test.go
- Published-read and non-authority boundary fixtures: services/core/internal/catalog/read_handlers_test.go
- No non-authority source may become catalog or checkout authority.
- Route/contract, DB, observability, and security evidence is recorded in docs/release/production-readiness/v2-024/evidence/verification-commands.json.

## Privacy And Security

- Evidence contains only safe IDs, hashes, counts, enums, reason codes, and artifact paths. It excludes source rows, object keys, signed URLs, prompts, support text, addresses, phone numbers, payment data, and idempotency keys.
- The required foundation usage guide path docs/agent-guides/v2-foundation-spec-usage.md is absent in this checkout. Foundation ownership and forbidden dependencies are recorded here from AGENTS.md and the V2-024 plan instead of inventing a substitute dependency.

## Verification Ledger

| Command | Exit | Result | Summary | Artifacts | Artifact SHA-256 |
| --- | ---: | --- | --- | --- | --- |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs --test-name-pattern "V2-024"` | 0 | passed | V2-024 API contract and guard test run completed: tests=65 passed=65 failed=0. | none | none |
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"` | 0 | passed | V2-024 database gate test run completed: tests=119 passed=119 failed=0. | none | none |
| `node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs --test-name-pattern "V2-024"` | 0 | passed | V2-024 observability gate test run completed: tests=23 passed=23 failed=0. | none | none |
| `corepack pnpm api:generate --report json --spec V2-024` | 0 | passed | OpenAPI snapshot, generated TypeScript client, and manifest regenerated: passed=1 failed=0. | packages/api-contracts/openapi/storefront-api.v1.openapi.json, packages/api-contracts/openapi/core.v1.json, packages/api-client-ts/src/generated/core.ts, packages/api-client-ts/openapi-client-manifest.json | none |
| `corepack pnpm api:lint --report json --spec V2-024` | 0 | passed | API lint completed: passed=1055 failed=0. | docs/release/production-readiness/v2-024/evidence/api-lint.json | sha256:23e58b8256e210c3ff082ba490f7b91969b89e48a3c8ee95ff02425297551d24 |
| `corepack pnpm api:check-drift --report json --spec V2-024` | 0 | passed | API drift gate completed: passed=5 failed=0. | docs/release/production-readiness/v2-024/evidence/api-check-drift.json | sha256:04249cd8f5b92b95522da2f3fcfb8b1e5bbf2fd529c6a61305db33e028e2a0df |
| `corepack pnpm api:compat --report json --spec V2-024` | 0 | passed | API compatibility gate completed: passed=2 failed=0. | docs/release/production-readiness/v2-024/evidence/api-compat.json | sha256:7ed2d0de6148a59bd72be360dd2788ef13291004d89f0a19b161c89df56fdcb2 |
| `corepack pnpm db:migration:check --report json --spec V2-024` | 0 | passed | Database migration gate completed: passed=56 failed=0. | docs/release/production-readiness/v2-024/evidence/db-migration-check.json | sha256:19ea50ac0e6fd1da1e14867d05fc526f51521535f5cf12c8188708bfbfc5e3bb |
| `corepack pnpm repo:observability -- --spec V2-024 --report json` | 0 | passed | Observability gate completed: passed=15 failed=0. | docs/release/production-readiness/v2-024/evidence/observability-gate.json | sha256:239d5a05d046e2bf66a681421bff76a0aa62403a46030694e1e7066a849a7d5b |
| `corepack pnpm repo:security -- --spec V2-024 --report json` | 0 | passed | Security gate completed: passed=35 failed=0. | docs/release/production-readiness/v2-024/evidence/security-gate.json | sha256:ad4fb1ecabfabd3a253f53f25a242d06052982c7b2332e6288e3207a9925d8be |
| `corepack pnpm repo:test:unit --report json` | 1 | failed | Repository unit suite completed: passed=451 failed=4. Failures are V2-032 forbidden-scope checklist and collector tests outside V2-024-07 ownership. | none | none |
| `corepack pnpm repo:typecheck --report json` | 0 | passed | Repository TypeScript typecheck completed: passed=1 failed=0. | none | none |
| `corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md` | 1 | failed | Packet generation wrote a blocked reviewer packet: repository unit evidence recorded passed=451 failed=4 in V2-032 forbidden-scope checklist and collector tests. | docs/release/production-readiness/v2-024/reviewer-packet.md | none |

## V2-024 Changed Files

docs/release/production-readiness/v2-024/evidence/api-check-drift.json
docs/release/production-readiness/v2-024/evidence/api-compat.json
docs/release/production-readiness/v2-024/evidence/api-lint.json
docs/release/production-readiness/v2-024/evidence/db-migration-check.json
docs/release/production-readiness/v2-024/evidence/observability-gate.json
docs/release/production-readiness/v2-024/evidence/security-gate.json
docs/release/production-readiness/v2-024/evidence/v2-024-07-verification.md
docs/release/production-readiness/v2-024/evidence/verification-commands.json
docs/release/production-readiness/v2-024/reviewer-packet.md
docs/release/production-readiness/v2-024/v2-024-07-review-loop.md
scripts/repo/fixtures/v2-024/catalog-observability.prom
.gitleaks.toml
packages/api-client-ts/openapi-client-manifest.json
packages/api-client-ts/src/generated/core.ts
packages/api-contracts/openapi/core.v1.json
packages/api-contracts/openapi/storefront-api.v1.openapi.json
scripts/repo/api-gate.test.mjs
scripts/repo/api-gate.ts
scripts/repo/observability-gate.test.mjs
scripts/repo/observability-gate.ts
scripts/repo/production-readiness-evidence.ts
scripts/repo/production-readiness-gate.ts
scripts/repo/production-readiness-pack.ts
scripts/repo/production-readiness.test.mjs
services/core/internal/api/openapi.go
services/core/internal/api/route_record.go
services/core/internal/catalog/publish.go
services/core/internal/catalog/publish_test.go
services/core/internal/catalog/read_handlers.go
services/core/internal/catalog/snapshot.go
services/core/internal/catalog/snapshot_test.go
services/core/internal/catalog/visibility.go
services/core/internal/db/tenant_context.go
services/core/internal/observability/metrics.go
services/core/internal/observability/observability_test.go
services/core/internal/observability/storefront_runtime.go

## V2-024 Diff Stat

.gitleaks.toml                                     |  13 +-
 .../api-client-ts/openapi-client-manifest.json     |   4 +-
 packages/api-client-ts/src/generated/core.ts       |   6 +-
 packages/api-contracts/openapi/core.v1.json        |  92 +++-
 .../openapi/storefront-api.v1.openapi.json         |  92 +++-
 scripts/repo/api-gate.test.mjs                     |  63 ++-
 scripts/repo/api-gate.ts                           | 236 +++++++++++
 scripts/repo/observability-gate.test.mjs           |  52 ++-
 scripts/repo/observability-gate.ts                 | 107 ++++-
 scripts/repo/production-readiness-evidence.ts      |  25 +-
 scripts/repo/production-readiness-gate.ts          | 470 ++++++++++++++++++++-
 scripts/repo/production-readiness-pack.ts          | 175 +++++++-
 scripts/repo/production-readiness.test.mjs         | 375 ++++++++++++++++
 services/core/internal/api/openapi.go              |  46 +-
 services/core/internal/api/route_record.go         | 129 +++---
 services/core/internal/catalog/publish.go          |  24 +-
 services/core/internal/catalog/publish_test.go     |  49 ++-
 services/core/internal/catalog/read_handlers.go    |  78 +++-
 services/core/internal/catalog/snapshot.go         |   7 +-
 services/core/internal/catalog/snapshot_test.go    |  72 ++++
 services/core/internal/catalog/visibility.go       |  11 +-
 services/core/internal/observability/metrics.go    |   9 +-
 .../internal/observability/observability_test.go   |  30 ++
 .../internal/observability/storefront_runtime.go   |  36 ++
 24 files changed, 2074 insertions(+), 127 deletions(-)

## Reviewed Checkout

- Commit: 95c0aede39ff8b75d01e67f6de1a02923be8858b

## Independent Reviewer Verdict

BLOCK_NOT_PRODUCTION_READY

The V2-024-07 packet is intentionally initialized as blocked. Only the independent V2-024-08 reviewer may record APPROVE_PRODUCTION_READY after fresh evidence is complete. Conditional approval is blocking.

## Current Verification Blockers

- Invalid verification evidence for corepack pnpm repo:test:unit --report json: exit_code must be 0; result must be passed; status must be pass
- V2-024 verification ledger is missing 0 commands or has 1 invalid entries.

Expected reviewer artifact: docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md
