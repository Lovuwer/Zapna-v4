# V2-016 Plan 15: Observability, Rollback, and Release Evidence

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-15-release-evidence`, then `executing-plans`. Apply Ponytail full mode and add only gates/evidence that prove V2-016’s declared production surface.

**Goal:** Make V2-016 operable and independently reviewable with real backend, database, Android, privacy, rollback, and dependency evidence.

**Architecture:** A final integration worktree adds spec-aware gates, runbooks, bounded telemetry assertions, and a production-readiness packet. It changes no picking business behavior.

**Tech Stack:** Repository Node gate runner, Go tests, Expo/EAS evidence, JSON evidence schemas, operational documentation.

---

## Scope, evidence, and ownership

Own only:

```text
docs/runbooks/release/V2-016-picker-workflow.md
docs/runbooks/security/V2-016-picker-incident.md
docs/release/production-readiness/v2-016/README.md
docs/release/production-readiness/v2-016/reviewer-packet.md
docs/release/production-readiness/v2-016/evidence/**
scripts/repo/observability-gate.ts
scripts/repo/observability-gate.test.mjs
scripts/repo/production-readiness-pack.ts
scripts/repo/production-readiness-gate.ts
scripts/repo/production-readiness.test.mjs
scripts/repo/production-readiness-evidence.ts
scripts/repo/production-readiness-evidence.test.mjs
scripts/repo/db-gate.ts
scripts/repo/db-gate.test.mjs
scripts/repo/source-truth-forbidden-scope-gate.ts
scripts/repo/source-truth-forbidden-scope-gate.test.mjs
scripts/launch/v2-016-picker-smoke.ts
scripts/launch/v2-016-picker-smoke.test.mjs
scripts/launch/v2-016-android-device-lab.ts
scripts/launch/v2-016-android-device-lab.test.mjs
package.json
```

`docs/release/production-readiness/v2-016/reviews/**` is explicitly excluded and owned only by independent Plans 02/04/06/08/10/12/14/16/17.

Plans 08, 10, 12, and 14 must approve their slices. Current production readiness falls back for unknown specs. Plan 06 must already have approved callable generation and the existing storefront-usage repair; Plan 15 only verifies it. V2-001 currently has fixture EAS/update IDs, synthetic smoke, no device-lab command, unresolved BD-001, and other global production blockers. This plan adds V2-016-specific runners/evidence but cannot waive those inherited blockers. Do not edit product, OpenAPI, generated, transaction, UI, or independent-review files in this plan.

## Required evidence contract

The packet records command, UTC timestamp, git SHA, exit code, summary, and artifact digest for:

- Go unit/race/vet plus real Postgres migration/RLS/concurrency/failure tests.
- API lint/generation drift and exactly-eight-route forbidden-scope scan.
- Picker native unit/rendered tests, typecheck/lint/Expo doctor, Android device-lab smoke, large-font and screen-reader checks.
- Dynamic bearer, AbortSignal, secure logout purge, native Kratos handoff, no offline replay, PII/secret scrub.
- Claim and cancellation race, all mutation idempotency, transaction rollback, audit/outbox, delivery/pickup handoff.
- Metrics/traces/log samples, alert evaluation, dashboard/runbook ownership.
- Route-disable/runtime/app/data rollback rehearsal with measured drain and recovery.

`v2-016-picker-smoke.ts` requires nonempty `ZAPNA_TEST_DATABASE_URL` and `ZAPNA_CORE_BASE_URL`, creates only namespaced test data, and writes `evidence/runtime-smoke.json`. `v2-016-android-device-lab.ts` requires `EAS_PROJECT_ID`, `EAS_BUILD_ID`, `EAS_BUILD_GIT_SHA`, `ANDROID_DEVICE_PROVIDER`, and `ANDROID_DEVICE_POOL`; it rejects fixture values or a SHA mismatch and writes schema `v2-016.android-device-lab.v1` with build/project/SHA, device profile, TalkBack/large-font cases, picker-flow results, rollback release IDs, timestamps, artifact URIs, and digests.

No evidence artifact may contain a database URL, phone, OTP, token, device secret, address, customer text, or production identifier.

## Ordered tasks

### Task 1: Add failing V2-016 gate contracts

**Required skills:** Ponytail, `tdd`, `verification-before-completion`, `zapna-pii-scrubber-india`, `zapna-with-tenant`.

1. Add RED cases to the exact owned `*.test.mjs` files showing unknown-spec fallback, deferred picker tests, legacy route leakage, missing DB/RLS checks, and missing reviewer configuration.
2. Run `node --experimental-strip-types --test scripts/repo/production-readiness*.test.mjs scripts/repo/db-gate.test.mjs scripts/repo/source-truth-forbidden-scope-gate.test.mjs`; expected RED for each named gap, then GREEN after step 3.
3. Add the minimum explicit V2-016 command/reviewer/artifact configuration. Verify Plan 05's `storefront-api:usage` artifact and exit `0`; block if absent or failing and never edit generator/usage-gate files here.

### Task 2: Add observability, smoke, and rollback evidence

**Required skills:** Ponytail, `tdd`, `systematic-debugging`, `verification-before-completion`, `zapna-pii-scrubber-india`.

1. Add RED telemetry tests for bounded server operation labels, mutation outcome/rate/latency, idempotency conflict, transaction retry/rollback, and PII denial. Mobile stale/offline behavior is device/test evidence because no client telemetry transport exists.
2. Run `node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs scripts/launch/v2-016-picker-smoke.test.mjs scripts/launch/v2-016-android-device-lab.test.mjs`; expected RED because the V2-016 cases/runners do not exist.
3. Implement gate assertions and the smoke runner; the runner creates isolated tenant data, exercises all routes/failures, and cleans up only its own fixtures.
4. Write runbooks with owners, symptoms, dashboards, alert thresholds, diagnosis, route disable/drain, app rollback, retention-safe Down criteria, and escalation.
5. Re-run the exact step 2 command; expected GREEN, including fail-closed missing-environment cases.

### Task 3: Generate immutable evidence

**Required skills:** Ponytail, `verification-before-completion`, `requesting-code-review`, `review-failure-invariants`.

Run:

```powershell
Push-Location services/core
go test ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core -count=1
go vet ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core
Pop-Location
docker run --rm -v "${PWD}:/workspace" -w /workspace/services/core golang:1.26.4-bookworm go test -race ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core -count=1
corepack pnpm --filter @zapna/picker-app test
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm --filter @zapna/picker-app lint
corepack pnpm --filter @zapna/picker-app expo:doctor
corepack pnpm repo:test:unit
corepack pnpm repo:security
corepack pnpm db:migration:check --report json --spec V2-016
corepack pnpm api:lint --report json --spec V2-016
corepack pnpm api:check-drift --report json --spec V2-016
corepack pnpm api:compat --report json --spec V2-016
corepack pnpm storefront-api:usage --report json --spec V2-016
corepack pnpm source-truth:forbidden-scope --spec V2-016 --report json
corepack pnpm repo:observability --spec V2-016 --report json
node --experimental-strip-types scripts/launch/v2-016-picker-smoke.ts --out docs/release/production-readiness/v2-016/evidence/runtime-smoke.json
node --experimental-strip-types scripts/launch/v2-016-android-device-lab.ts --out docs/release/production-readiness/v2-016/evidence/android-device-lab.json
corepack pnpm production-readiness:pack -- --spec V2-016 --out docs/release/production-readiness/v2-016/reviewer-packet.md --evidence docs/release/production-readiness/v2-016/evidence/verification-commands.json
corepack pnpm repo:production-ready -- --spec V2-016 --packet docs/release/production-readiness/v2-016/reviewer-packet.md --report json
git diff --check
```

Expected slice evidence: local/unit/gate tests and fail-closed runner tests exit `0`, real tests are nonzero, and packet digests match. The live smoke/device commands exit `0` only with their named environments and real artifacts; otherwise they fail nonzero and record a production blocker. `repo:production-ready` is expected to exit nonzero with `BLOCK_NOT_PRODUCTION_READY` while BD-001, EAS/device, immutable-storage, observability, or other inherited blockers remain. Plan 16 may still approve the fail-closed Plan 15 slice; only Plan 17 expects an all-zero readiness rerun after every blocker clears.

## Transactions, security, failure, retry, and rollback

This plan changes no transaction. Tests prove rollback on injected DB/audit/outbox failure and bounded retries. Evidence generation fails closed on missing, stale, malformed, PII-bearing, wrong-SHA, or zero-test artifacts. RLS evidence requires real Postgres. Rollback order is route disable, drain, runtime rollback, app channel rollback, verify reads, then retention-approved Down; never delete audit/outbox first.

## Dependencies, concurrency, and acceptance

Runs after all implementation slices; no concurrent global gate/evidence editor. Accept when gates are V2-016-specific, all required commands and external Android/rollback drills have fresh artifacts, runbooks name owners and failure behavior, and independent review input is complete.

Request independent `gpt-5.6 Luna` review at `xhigh` for security/privacy, observability, rollback, release evidence, zero-test/fallback escapes, and production gate honesty. Fix every P0-P2 and repeat verification/review until no material finding remains.
