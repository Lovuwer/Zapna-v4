# V2-050 Expo EAS Release Rollout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Configure Expo EAS runtime/channel policy and persist EAS rollout decisions, monitor evidence, rollback evidence, and mobile release facts exactly as V2-050 requires.
**Architecture:** The mobile app configs encode the runtime/channel rules, release pipelines write `mobile_app_release`, rollout decisions are persisted before or with EAS actions, and rollout monitoring blocks invalid percentage increases or promotions.
**Tech Stack:** Expo Router, EAS Build, EAS Update, TypeScript 5.8.3, Node.js 22.16.0, Go 1.26.4, Postgres 16.8.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Required spec sections: FR-050-009, EAS rollout decision endpoint, EAS Rollout State Machine, Background Jobs and Async Work, Permissions Matrix, Failure Modes, Testing Plan Mobile/EAS tests, Acceptance Criteria, Rollout Plan items 6 and 11, Rollback Plan EAS update rollback
- Existing mobile roots: `apps/customer-app`, `apps/picker-app`, and `apps/rider-app`
- Existing Expo gate: `scripts/repo/expo-gate.ts` and `scripts/repo/expo-gate.test.mjs`
- Data dependency: `docs/plans/V2-050/V2-050-01-registry-data-model.md`
- Admin endpoint dependency: `docs/plans/V2-050/V2-050-06-admin-audit-support-operations.md`

## Mandatory Worker Skills

- [x] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [x] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [x] If EAS credentials, staging builds, or device-lab evidence are unavailable, mark the affected production evidence command `blocked` with the exact missing secret, build id, channel, runtime, or approval.
- [x] Hand this slice to the independent production-readiness review in `V2-050-08-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Modify: `apps/customer-app/eas.json`
- Modify: `apps/customer-app/app.config.ts`
- Modify: `apps/customer-app/src/app-metadata.ts`
- Modify: `apps/customer-app/package.json`
- Modify: `apps/picker-app/eas.json`
- Modify: `apps/picker-app/app.config.ts`
- Modify: `apps/picker-app/src/app-metadata.ts`
- Modify: `apps/picker-app/package.json`
- Modify: `apps/rider-app/eas.json`
- Modify: `apps/rider-app/app.config.ts`
- Modify: `apps/rider-app/src/app-metadata.ts`
- Modify: `apps/rider-app/package.json`
- Modify: `scripts/repo/expo-gate.ts`
- Modify: `scripts/repo/expo-gate.test.mjs`
- Create: `services/core/internal/apiversioning/eas_rollout.go`
- Create: `services/core/internal/apiversioning/eas_rollout_test.go`
- Create: `services/core/internal/jobs/eas_rollout_monitor.go`
- Modify: `services/core/internal/jobs/jobs_test.go`
- Create: `docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json`
- Create: `docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json`

## Tasks

- [x] Configure Expo EAS profiles for all three mobile apps.
  - Define `development` profile with EAS environment `development`, channel `development`, and development client/internal distribution.
  - Define `preview` profile with EAS environment `preview`, channel `preview`, and internal distribution for PR and device-lab smoke.
  - Define `staging` profile with EAS environment `preview`, channel `staging`, and TestFlight/Play beta or internal distribution.
  - Define `production` profile with EAS environment `production`, channel `production`, and app-store distribution.
  - Set `cli.appVersionSource = "remote"`.
  - Set `build.production.autoIncrement = true`.

- [x] Enforce runtime version policy in app config.
  - Keep `runtimeVersion` as `{ "policy": "appVersion" }` for customer, picker, and rider unless mobile platform owner and release owner approve stricter manual policy evidence.
  - Increment production native app `version` for every store binary release.
  - Do not put EAS secrets or private values in app config public fields.
  - Prevent production users from dynamically switching EAS channels.

- [x] Extend the Expo gate.
  - Add per-app `eas:validate` scripts that run the repo Expo validation for the app root without publishing, building, or contacting production services.
  - Fail when any mobile app lacks development, preview, staging, or production profile.
  - Fail when staging does not use channel `staging` or production does not use channel `production`.
  - Fail when production lacks remote app version source or auto-increment.
  - Fail when runtime policy differs from `appVersion` without approval evidence.
  - Fail when app config exposes private EAS secrets or environment values.
  - Emit gate-output JSON with app, platform, channel, runtime policy, and profile findings.

- [x] Persist mobile release facts.
  - Import or write `mobile_app_release` rows for each app/platform/update channel with native version, build number, runtime version, API-client version, EAS build id, store release track, status, production release sequence, activation timestamp, and release timestamp.
  - Make `mobile_app_release` the only source of truth for production native release cycle counting.
  - Ensure each mobile binary records the bundled `@zapna/api-client-ts` version.
  - Prevent force-upgrade-capable policies from activating when platform-specific store/internal distribution URLs are missing.

- [x] Implement EAS rollout state validation.
  - Allow `planned -> staging_published` only with `eas update --channel staging` artifact ID and commit SHA.
  - Allow `staging_published -> production_rollout_started` only after staging smoke passes against the same runtime as production.
  - Allow `production_rollout_started -> production_rollout_increased` only after error/crash thresholds pass.
  - Allow `production_rollout_started -> reverted` with release-owner decision and EAS revert/republish evidence.
  - Allow `production_rollout_increased -> production_active` only after 100 percent rollout and monitoring window pass.
  - Allow `production_active -> rolled_back` only with EAS rollback or store-release halt/new binary evidence.
  - Enforce one non-terminal rollout per `(app, platform, channel, runtime_version)`.

- [x] Implement rollout decision persistence.
  - Ensure every staging publish, production rollout start, rollout percentage increase, freeze, revert, republish, production activation, and binary rollback decision is recorded in `eas_rollout_decision`.
  - Require release-owner approval for rollout start, percentage changes, revert, republish, activation, and binary rollback.
  - Require EAS update group id for update decisions.
  - Require rollback artifact id for revert, republish, and rollback decisions.
  - Store evidence JSON with staging smoke ID, metrics window, crash/error thresholds, support note, and EAS CLI/dashboard artifact references.
  - Treat EAS dashboard state as evidence only, not source of truth.

- [x] Add `eas_rollout_monitor` job.
  - Run every 5 minutes during active rollouts.
  - Read crash, API error, version-policy error, update, and support-spike metrics for the rollout id.
  - Append monitor evidence used by the admin decision endpoint.
  - Block percentage increases when thresholds fail.
  - Alert when EAS production rollout error rate exceeds the release threshold for 10 minutes.
  - Keep the job idempotent by `(job_name, window_start, rollout_id)`.

- [x] Add EAS rollback evidence support.
  - Support `revert_update`, `republish_previous`, and `rollback_binary` decisions through the rollout decision model.
  - Preserve previous EAS artifact IDs and commit SHA evidence.
  - Document that binary rollback requires staged rollout halt or a new store build and is not instant.
  - Add rollback drill fixture evidence for revert/republish and binary rollback paths.

- [x] Add mobile/EAS tests.
  - Test customer, picker, and rider fixtures for each platform/channel/runtime state.
  - Test staging update smoke uses the same runtime as production before production rollout evidence is accepted.
  - Test compatible JS/assets update is allowed for matching runtime.
  - Test native dependency, native config, permission, entitlement, plugin, custom native module, or Expo SDK change requires a new build before dependent update publication.
  - Test rollout monitor blocks percentage increase when simulated error threshold fails.
  - Test decision endpoint rejects percentage increase without persisted monitor evidence.

## Verification Commands

```powershell
corepack pnpm repo:expo -- --spec V2-050 --report json
corepack pnpm --filter @zapna/customer-app eas:validate
corepack pnpm --filter @zapna/picker-app eas:validate
corepack pnpm --filter @zapna/rider-app eas:validate
node --experimental-strip-types --test scripts/repo/expo-gate.test.mjs
corepack pnpm --filter @zapna/customer-app typecheck
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm --filter @zapna/rider-app typecheck
Push-Location services/core; go test ./internal/apiversioning -run TestEASRollout -count=1; Pop-Location
Push-Location services/core; go test ./internal/jobs -run TestEASRolloutMonitor -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
```

Expected output:

- Expo gate exits `0` only when all customer, picker, and rider EAS profiles, channels, runtime policy, remote app version source, production auto-increment, and secret exposure checks pass.
- Mobile app typechecks pass.
- Go tests pass for EAS rollout state transitions, one-active-rollout conflict, evidence requirements, rollback decisions, and monitor threshold blocking.
- Full Go tests pass.

Fresh verification evidence:

- Red test evidence before implementation:
  - `node --experimental-strip-types --test scripts/repo/expo-gate.test.mjs`
    - Exit code: `1`
    - Summary: `1` existing test passed, `2` new V2-050 Expo tests failed because V2-050 gate checks were not implemented.
    - Artifacts: none.
  - `Push-Location services/core; go test ./internal/apiversioning -run TestEASRollout -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
    - Exit code: `1`
    - Summary: build failed because EAS rollout decision types, validator, and service did not exist.
    - Artifacts: none.
  - `Push-Location services/core; go test ./internal/jobs -run TestEASRolloutMonitor -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
    - Exit code: `1`
    - Summary: build failed because EAS rollout monitor types and job did not exist.
    - Artifacts: none.
  - `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs`
    - Exit code: `1`
    - Summary: audit-atomicity regression failed before the final fix because the DB gate still accepted old null-to-non-null EAS audit attachment behavior.
    - Artifacts: none.

- `node --experimental-strip-types --test scripts/repo/expo-gate.test.mjs`
  - Exit code: `0`
  - Summary: `4` tests passed; covers V2-050 valid profile/runtime/remote versioning, negative prefixed-channel/secret fixtures, and evidence fixture rejection for rollback decisions missing EAS update group evidence.
  - Artifacts: none.
- `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs`
  - Exit code: `0`
  - Summary: `19` tests passed; includes regressions that require `eas_rollout_decision.audit_event_id` to be mandatory and `api_audit_log`-backed at insert time, and reject the old audit-attachment trigger path.
  - Artifacts: none.
- `corepack pnpm db:migration:check --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, status `pass`, `15` passed checks, `0` failures; EAS decision check verifies insert-only decisions with mandatory `api_audit_log` evidence.
  - Artifacts: none.
- `corepack pnpm repo:expo -- --spec V2-050 --report json`
  - Exit code: `0`
  - Summary: gate result `passed`, status `pass`, `57` passed checks, `0` failures; includes EAS rollout decision/evidence fixture validation and row-level `mobile_app_release` fixture validation.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json`; `docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json`.
- `corepack pnpm --filter @zapna/customer-app eas:validate`
  - Exit code: `0`
  - Summary: V2-050 app gate result `passed`, status `pass`, `21` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json`; `docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json`.
- `corepack pnpm --filter @zapna/picker-app eas:validate`
  - Exit code: `0`
  - Summary: V2-050 app gate result `passed`, status `pass`, `21` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json`; `docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json`.
- `corepack pnpm --filter @zapna/rider-app eas:validate`
  - Exit code: `0`
  - Summary: V2-050 app gate result `passed`, status `pass`, `21` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json`; `docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json`.
- `corepack pnpm --filter @zapna/customer-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/picker-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/rider-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/apiversioning -run TestEASRollout -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning`; covers rollout transitions, evidence, approval, stale expected-version rejection, atomic decision persistence with no partial mutation on store/audit failure, rollback evidence, monitor evidence requirement, threshold evidence checks, JSON evidence field names, and native-change classification.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/apiversioning -run TestRegistryStoreEASRolloutDecisionConstraints -count=1 -v; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: live Postgres-backed EAS rollout decision constraint test passed against disposable Docker Postgres 16.8 at `postgres://zapna_test:zapna_test@127.0.0.1:51227/zapna_test?sslmode=disable`; migrations `202606280001` and `202606280050` applied, and the test passed without skip.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/db -run Test -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/db`; V2-050 query surface compiles with non-null EAS audit IDs and monitor evidence queries.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/jobs -run TestEASRolloutMonitor -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/jobs`; covers threshold blocking, second-failed-5-minute-window production alert, monitor evidence append, idempotency by rollout/window, and scheduled 5-minute active-rollout discovery/execution through the monitor store contract.
  - Artifacts: none.
- `Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: all Go packages passed; `internal/buildinfo` reported `[no test files]`.
  - Artifacts: none.
- `git diff --check`
  - Exit code: `0`
  - Summary: no whitespace errors; Windows LF-to-CRLF normalization warnings only.
  - Artifacts: none.

No live EAS publishing, store submission, staging build, or device-lab command is part of this slice's non-mutating verification command list. The V2-050 evidence commands above run without EAS credentials and attach fixture evidence only; live rollout credentials and device-lab proof remain production-enablement inputs for final V2-050 review.

Independent review evidence:

- `019f0ff1-873e-7ea0-996f-470fb821464c` (`Descartes`) reviewed the mobile/Expo/evidence scope and returned `APPROVE_PRODUCTION_READY` after rerunning Expo gate, per-app EAS validation/typecheck, focused Go monitor/rollout checks, and `git diff --check`.
- `019f0ff1-305b-76a3-a8c1-90b26adfa458` (`Kuhn`) initially returned `BLOCK_NOT_PRODUCTION_READY` for DB-level EAS audit atomicity. After the schema/query/gate fix made `eas_rollout_decision.audit_event_id` mandatory and `api_audit_log`-backed at insert time, Kuhn re-reviewed and returned `APPROVE_PRODUCTION_READY`. The previously skipped DB-backed integration was later rerun with `ZAPNA_TEST_DATABASE_URL` against disposable Docker Postgres 16.8 and passed.

## Acceptance Criteria

- [x] Expo `eas.json` profiles and app config satisfy V2-050 runtime/channel rules for customer, picker, and rider.
- [x] Production native releases use remote app version source and auto-increment.
- [x] EAS staging verification uses the same runtime as production before production rollout evidence is accepted.
- [x] Every EAS rollout transition has persisted `eas_rollout_decision` evidence and release-owner approval where required.
- [x] Rollout monitor blocks percentage increases when error/crash thresholds fail.
- [x] EAS update rollback, republish, persisted decision rollback evidence, and binary rollback drills are represented in release evidence.
