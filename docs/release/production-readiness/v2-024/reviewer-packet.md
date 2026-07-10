# V2-024 Production Readiness Reviewer Packet

Commit SHA: e442c384a7c5d89bcc74a9d5724f7e7f75ccfb7d
Evidence Checkout: commit_sha=e442c384a7c5d89bcc74a9d5724f7e7f75ccfb7d dirty=false dirty_paths_sha256=sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 dirty_tree_sha256=sha256:646df2a0588d12392775ab77f2f2443ab2c13cfcc284d04bb597b02caf6be723 dirty_path_count=0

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
| `corepack pnpm api:lint --report json --spec V2-024` | 0 | passed | API lint completed: passed=1055 failed=0. | docs/release/production-readiness/v2-024/evidence/api-lint.json | sha256:d7622a1786392f3cc73b23a50c5d02082b3dd32d6a84de4dc99dc71b1aba753b |
| `corepack pnpm api:check-drift --report json --spec V2-024` | 0 | passed | API drift gate completed: passed=5 failed=0. | docs/release/production-readiness/v2-024/evidence/api-check-drift.json | sha256:03136c985e03364d6486fa637a0299f8fe36df890a6514e4125f47a71b0cee50 |
| `corepack pnpm api:compat --report json --spec V2-024` | 0 | passed | API compatibility gate completed: passed=2 failed=0. | docs/release/production-readiness/v2-024/evidence/api-compat.json | sha256:bf6b5ce59c19b0415950f7b1a3281ab03d5ea79fb821f7f8f5a43e8ea365bb64 |
| `corepack pnpm db:migration:check --report json --spec V2-024` | 0 | passed | Database migration gate completed: passed=56 failed=0. | docs/release/production-readiness/v2-024/evidence/db-migration-check.json | sha256:2886f2d88a2cd450f830fa4101cd40dbfbdee5d4968bd1246ccc42b4d260f348 |
| `corepack pnpm repo:observability -- --spec V2-024 --report json` | 0 | passed | Observability gate completed: passed=15 failed=0. | docs/release/production-readiness/v2-024/evidence/observability-gate.json | sha256:8619127fecfba05517e40811df0d7c20eaabb6a9a8350f3b4c1763bc9a18fff8 |
| `corepack pnpm repo:security -- --spec V2-024 --report json` | 0 | passed | Security gate completed: passed=35 failed=0. | docs/release/production-readiness/v2-024/evidence/security-gate.json | sha256:c89a5561f3d969072a631d7cdad8a453229b290c5fa5b47493c52279bc212177 |
| `corepack pnpm repo:test:unit --report json` | 1 | failed | Repository unit suite completed: passed=453 failed=4. Failures are V2-032 forbidden-scope checklist and collector tests outside V2-024-07 ownership. | none | none |
| `corepack pnpm repo:typecheck --report json` | 0 | passed | Repository TypeScript typecheck completed: passed=1 failed=0. | none | none |
| `corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md` | 0 | passed | Blocked V2-024 reviewer packet generated; the repository-unit command records four V2-032 forbidden-scope checklist and collector failures. | docs/release/production-readiness/v2-024/reviewer-packet.md | none |

## V2-024 Changed Files

docs/release/production-readiness/v2-024/evidence/api-check-drift.json
docs/release/production-readiness/v2-024/evidence/api-compat.json
docs/release/production-readiness/v2-024/evidence/api-lint.json
docs/release/production-readiness/v2-024/evidence/db-migration-check.json
docs/release/production-readiness/v2-024/evidence/observability-gate.json
docs/release/production-readiness/v2-024/evidence/security-gate.json
docs/release/production-readiness/v2-024/evidence/verification-commands.json
docs/release/production-readiness/v2-024/reviewer-packet.md

## V2-024 Diff Stat

.../v2-024/evidence/api-check-drift.json           | 12 ++--
 .../v2-024/evidence/api-compat.json                | 12 ++--
 .../v2-024/evidence/api-lint.json                  | 12 ++--
 .../v2-024/evidence/db-migration-check.json        | 12 ++--
 .../v2-024/evidence/observability-gate.json        | 12 ++--
 .../v2-024/evidence/security-gate.json             | 12 ++--
 .../v2-024/evidence/verification-commands.json     | 76 +++++++++++-----------
 .../production-readiness/v2-024/reviewer-packet.md | 31 +++++----
 8 files changed, 89 insertions(+), 90 deletions(-)

## Reviewed Checkout

- Commit: e442c384a7c5d89bcc74a9d5724f7e7f75ccfb7d

## Independent Reviewer Verdict

BLOCK_NOT_PRODUCTION_READY

The V2-024-07 packet is intentionally initialized as blocked. Only the independent V2-024-08 reviewer may record APPROVE_PRODUCTION_READY after fresh evidence is complete. Conditional approval is blocking.

## Current Verification Blockers

- Invalid verification evidence for corepack pnpm repo:test:unit --report json: exit_code must be 0; result must be passed; status must be pass
- V2-024 verification ledger is missing 0 commands or has 1 invalid entries.

Expected reviewer artifact: docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md
