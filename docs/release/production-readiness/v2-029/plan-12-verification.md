# V2-029 Plan 12 Verification

**Slice:** `V2-029-12-authenticated-variant-cache`

**Status:** Task 6 implementation, focused cloud verification, and the
independent review/repair loop are complete. Plan 08 owns the one
production-shaped live session; this record does not claim live release
evidence.

**Verified at (UTC):** `2026-07-17T19:28:18Z`

**Delivery branch:** `codex/v2-029-completion`

**Verified parent:** `714744fc030d0ffd1b742efc6294c70aad82bb73`

**Verified implementation:** `36a5cd581541e6c0899d015765a617e05f2d669a`

## Foundation And Scope

- V2-004 owns runtime, PostgreSQL/RLS, and shared worker foundations.
- V2-026 owns service identity, capability, and audit authority.
- V2-050 owns route lifecycle, OpenAPI, and generated-client boundaries.
- V2-001 owns repository security, release, and Compose gate conventions.
- V2-048 feature flags, rollout APIs, and kill-switch infrastructure remain
  forbidden dependencies.
- No new foundation, provider client, authentication path, cache service, or
  generated storefront operation was introduced.
- Plan 13 owns backup/restore. Plan 08 owns the consolidated live session.
  Plan 09 owns the exact-SHA production-readiness verdict.

## Task 6 Implementation Evidence

- Nginx proxies the exact opaque public variant path directly to the private
  body origin with `proxy_cache off`.
- The current candidate has no authorization subrequest, shared-cache
  key/lock/TTL/bypass, cache-status header, mode toggle, purge command, or
  persistent cache volume.
- The private authorize-only HTTP route remains temporarily as a deprecated
  V2-050 compatibility route, but Nginx and the RC harness have no path to call
  it. The released migration remains byte-identical; a later additive migration
  records the deprecation and replacement route without bypassing V2-050
  lifecycle transitions.
- The body origin returns `Cache-Control: no-store` and retains fixed-scope
  service authentication, forced tenant scope, transactional audit, exact
  processed-version authority, and bounded full-body verification.
- The RC harness now emits `v2-029.variant-origin-report.v1`. Its bounded plan
  verifies the no-cache runtime, two separately audited origin requests,
  guard revocation, current-state denial, origin outage, mTLS/SNI denial,
  query/header stripping, raw/finalized path denial, and the SHA-256 of each
  returned body against the candidate's persisted content hash. The
  reference/hash pair remains process-local and is absent from retained reports.
  Plan 08 must execute this plan against the one live candidate session.
- Provider normal and fault-state Go tests require structured JSON terminal
  `pass` evidence. Missing, duplicate, skipped, failed, or malformed terminal
  evidence fails closed even when the process exits zero.
- `provider.lifecycle_provenance` is derived from ordered command results,
  runtime identity checkpoints, KMS unpause/recovery, and slow-drain cleanup;
  it is no longer hard-coded.
- `upload-cache-candidate` remains only as candidate-fixture seeding and is not
  a shared delivery cache.
- Storefront OpenAPI, generated TypeScript client, and manifest remain
  unchanged. The private full-service snapshot retains the deprecated
  compatibility route until the remaining V2-050 lifecycle transitions are
  separately authorized.

## Fresh Cloud Verification

All commands ran on GCP worker `zapna-v2-029-test`, project
`project-af259118-12be-4c1f-ad9`. The broad gates ran from
`/home/jtkongogle25_gmail_com/zapna-v2-029-plan12-20260718a`; the final
runtime/OpenAPI lifecycle repair ran from the clean exact-parent archive at
`/home/jtkongogle25_gmail_com/zapna-v2-029-plan12-lifecycle-4ede536` with only
the three `36a5cd5` files overlaid. No local Docker, build, or test command was
used.

### RED

| Command | Exit | Result |
| --- | ---: | --- |
| `node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs` | 1 | 5 passed, 3 failed on the former shared-cache and launcher behavior. |
| `node --experimental-strip-types --test --test-name-pattern=V2-029 scripts/repo/api-gate.test.mjs` | 1 | 15 passed, 2 failed on the active authorize-only route. |
| `go test ./internal/api ./internal/uploads -run VariantOrigin -count=1` | 1 | Both packages failed on the active route and cacheable origin response. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-stack.test.mjs` | 1 | 84 passed, 4 failed before current-state denial and response-body hash verification were implemented. |

### GREEN

| Command | Working directory | Exit | Result |
| --- | --- | ---: | --- |
| `node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs` | repository root | 0 | 8 passed, 0 failed. |
| `node --experimental-strip-types --test --test-name-pattern=V2-029 scripts/repo/api-gate.test.mjs` | repository root | 0 | 17 passed, 0 failed. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-stack.test.mjs` | repository root | 0 | 88 passed, 0 failed in 12.2 seconds. |
| `node --experimental-strip-types --test --test-concurrency=8 infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs scripts/v2-029/upload-rc-stack.test.mjs scripts/v2-029/upload-rc-capabilities.test.mjs scripts/v2-029/upload-rc-synthetic.test.mjs` | repository root | 0 | 132 passed, 0 failed in 96.1 seconds after the final state/hash repair. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-seaweed-patch.test.mjs scripts/v2-029/upload-rc-helpers.test.mjs scripts/repo/api-gate.test.mjs tools/gate-runner/src/security-gate.test.mjs` | repository root | 0 | 125 passed, 0 failed in 5.2 seconds. |
| `go test ./internal/api ./internal/httpserver ./internal/uploads ./internal/apiversioning -count=1` | `services/core` | 0 | All four packages passed. |
| `go vet ./internal/api ./internal/httpserver ./internal/uploads ./internal/apiversioning` | `services/core` | 0 | All four affected packages passed vet. |
| `sudo -n env PATH=$PATH corepack pnpm db:v2-029:sqlc:verify` | repository root | 0 | Four generated sqlc files verified; elevated cleanup was needed only because the remote Docker daemon had created root-owned temporary output. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | repository root | 0 | V2-029 migration policy passed, including the additive deprecated-route lifecycle migration and maintenance migration. |
| `corepack pnpm v2-029:upload-rc:compose-policy -- --report json` | repository root | 0 | All Compose policy rules passed; shared cache configuration, purge controls, and persistent cache storage are absent. |
| `corepack pnpm api:generate --spec V2-029` | repository root | 0 | Full-service and filtered artifacts generated deterministically. |
| `corepack pnpm api:lint --report json --spec V2-029` | repository root | 0 | Gate passed. |
| `corepack pnpm api:check-drift --report json --spec V2-029` | repository root | 0 | Gate passed. |
| `corepack pnpm api:compat --report json --spec V2-029` | repository root | 0 | Gate passed; storefront compatibility remained additive/non-breaking. |
| `corepack pnpm repo:typecheck` | repository root | 0 | Repository typecheck passed. |
| `corepack pnpm repo:security -- --spec V2-029 --report json` | repository root | 0 | Pinned gitleaks, OSV Scanner, Syft, Grype, gosec, actionlint, and zizmor evidence all passed. The first environmental attempt failed only because the disposable source copy omitted `.git`; initializing metadata in that remote copy allowed the unchanged gate to pass. |
| `corepack pnpm repo:observability -- --spec V2-029 --report json` | repository root | 0 | Upload-service dashboards, alerts, and metric ownership passed. |
| `git diff --check` | completion worktree | 0 | No whitespace errors. |

The remote BuildKit builder `v2-029-remote` was healthy before verification,
and its retained cache totaled 22.32 GB. Remote logs are retained as
`/tmp/v2029-plan12-node-final.log`, `/tmp/v2029-security-retry.log`, and
`/tmp/v2029-observability.log`; generated scanner evidence is under
`artifacts/security/` in the isolated source snapshot. The worker must be
stopped after the review/repair loop or on any terminal outcome.

## Independent Review

The first exact-SHA reviews of `714744fc030d0ffd1b742efc6294c70aad82bb73`
returned material blockers:

- Luna high found that the rate-limit verifier sliced to the removed authorize
  location and that the retained evidence was not bound to an implementation
  SHA.
- Terra xhigh found that the additive route migration skipped the V2-050
  lifecycle from active directly to archived.

The repair keeps the private route at `deprecated`, records its replacement,
retains it only on the internal listener, removes every Nginx caller, scopes the
rate-limit verifier to the live variant block, and binds this evidence to
`36a5cd581541e6c0899d015765a617e05f2d669a`. Fresh affected cloud gates passed:
Nginx 8/8, V2-029 API gate 17/17, the four affected Go packages, migration
policy, API lint, drift, and compatibility all exited `0`. After Terra found
that the additive DB deprecation still conflicted with active runtime/OpenAPI
metadata, `36a5cd5` marked only the compatibility route deprecated in
`RouteRecord`, regenerated the private OpenAPI snapshot, and added a contract
test proving the body origin stays active. The final isolated cloud rerun
exited `0` for generation, 17/17 V2-029 API tests, all four affected Go
packages, API lint, drift, and compatibility.

Luna high returned `APPROVE_PLAN12_REVIEW_CLEAN` against exact implementation
`36a5cd581541e6c0899d015765a617e05f2d669a`. Terra xhigh found no remaining
runtime or V2-050 lifecycle defect; its final follow-up required only this
document to bind the fresh gates and review state to that exact implementation.
After the evidence-only commit `ade95c5836f0d91786fb5baec874d5758bd40fe2`,
Terra returned `APPROVE_PLAN12_PRODUCTION_READY` for the declared Plan 12 slice.

## Blockers And Verdict

- `future_full_spec_gate`: Plan 13 implementation is complete; its attended live
  backup/restore evidence remains pending in Plan 08.
- `external_evidence`: Plan 08 still requires deployment-owned secrets, an
  independent offsite target, and the one consolidated live session.
- `user_authority`: Plan 09 still requires the protected GitHub independent
  review environment and working GitHub Actions billing/quota.

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

Plan 12 is review-clean for its declared slice. Overall V2-029 production
readiness is not claimed because the separately owned Plan 08/09 gates above
remain unresolved.
