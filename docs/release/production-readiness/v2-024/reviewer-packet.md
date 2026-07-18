# V2-024 Production Readiness Reviewer Packet

Commit SHA: 6748675e3adf27392d93a3be624d5ed5e7de646c
Evidence Checkout: commit_sha=6748675e3adf27392d93a3be624d5ed5e7de646c dirty=false dirty_paths_sha256=sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 dirty_tree_sha256=sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 dirty_path_count=0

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
| `corepack pnpm api:lint --report json --spec V2-024` | 0 | passed | API lint completed: passed=1055 failed=0. | docs/release/production-readiness/v2-024/evidence/api-lint.json | sha256:1cd70d4e066de7135758e35b869360b4a9204506c51b72370b29ed9cf1797876 |
| `corepack pnpm api:check-drift --report json --spec V2-024` | 0 | passed | API drift gate completed: passed=5 failed=0. | docs/release/production-readiness/v2-024/evidence/api-check-drift.json | sha256:aa3a813a98b51b80df8ced03e5510b7319668f9b13fbd464f88d484ab8be23d5 |
| `corepack pnpm api:compat --report json --spec V2-024` | 0 | passed | API compatibility gate completed: passed=2 failed=0. | docs/release/production-readiness/v2-024/evidence/api-compat.json | sha256:4060429844aedf1e33f7b2b8d2f25f0f6d44705d337ca263f1ce5b043cba9cd3 |
| `corepack pnpm db:migration:check --report json --spec V2-024` | 0 | passed | Database migration gate completed: passed=56 failed=0. | docs/release/production-readiness/v2-024/evidence/db-migration-check.json | sha256:58ea4768ccde2f540263b32fc387865f079489f2736b615c93fa9fe152929c19 |
| `corepack pnpm repo:observability -- --spec V2-024 --report json` | 0 | passed | Observability gate completed: passed=15 failed=0. | docs/release/production-readiness/v2-024/evidence/observability-gate.json | sha256:1539bf599742ecb59a35c4c8b22c9c8ee16efd3f5356125b09ca5d26dd43fe72 |
| `corepack pnpm repo:security -- --spec V2-024 --report json` | 0 | passed | Security gate completed: passed=35 failed=0. | docs/release/production-readiness/v2-024/evidence/security-gate.json | sha256:e1b704a8f412d2e79d1095ee65236a8d133998bc8d7085a5bd46e8d02eb001c6 |
| `corepack pnpm repo:test:unit --report json` | 1 | failed | Repository unit suite completed: passed=454 failed=4. Failures are V2-032 forbidden-scope checklist and collector tests outside V2-024-07 ownership. | none | none |
| `corepack pnpm repo:typecheck --report json` | 0 | passed | Repository TypeScript typecheck completed: passed=1 failed=0. | none | none |
| `corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md` | 0 | passed | Blocked V2-024 reviewer packet generated; the repository-unit command records four V2-032 forbidden-scope checklist and collector failures. | docs/release/production-readiness/v2-024/reviewer-packet.md | none |

## V2-024 Changed Files

Changed-path evidence is bound to the reviewed checkout and verification ledger.

## V2-024 Diff Stat

Diff evidence is bound to the reviewed checkout and verification ledger.

## Reviewed Checkout

- Commit: 6748675e3adf27392d93a3be624d5ed5e7de646c

## Independent Reviewer Verdict

BLOCK_NOT_PRODUCTION_READY

The V2-024-07 packet is intentionally initialized as blocked. Only the independent V2-024-08 reviewer may record APPROVE_PRODUCTION_READY after fresh evidence is complete. Conditional approval is blocking.

## Current Verification Blockers

- Invalid verification evidence for corepack pnpm repo:test:unit --report json: exit_code must be 0; result must be passed; status must be pass
- V2-024 verification ledger is missing 0 commands or has 1 invalid entries.

Expected reviewer artifact: docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md
