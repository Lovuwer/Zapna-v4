# V2-001 Expo Release Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add Expo customer, picker, and rider app baselines plus release dry-run, mobile manifest, waiver, rollback, and observability evidence without unblocking production store submission.
**Architecture:** Each Expo app owns local `app.config.ts`, `eas.json`, route root, TypeScript config, and package scripts. Release evidence is schema-first: dry-run scripts produce manifests, waiver state, rollback pointer, smoke links, and observability links before any promotion.
**Tech Stack:** Expo SDK 56 stable train or later release-owner-approved stable train, React Native 0.85, React 19.2, Expo Router, EAS CLI, pnpm 10.12.1, JSON Schema, GitHub Actions, Grafana dashboard JSON, Prometheus/Alertmanager style alert rules.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming any task, checklist item, command, or plan is complete.
- [ ] Record fresh verification evidence for every command in this plan: command, exit code, pass/fail summary, and artifact path when one is produced.
- [ ] If any required command cannot run, mark this slice `blocked` with the exact missing tool, config, credential, or dependency.
- [ ] After this slice is verified by its implementation agent, hand it to the independent production-readiness review in `docs/plans/V2-001-05-production-readiness-review.md`.
- [ ] The implementation agent cannot self-approve production readiness.

## Owned Files And Directories

- `apps/customer-app/package.json`
- `apps/customer-app/app.config.ts`
- `apps/customer-app/eas.json`
- `apps/customer-app/tsconfig.json`
- `apps/customer-app/app/`
- `apps/customer-app/src/`
- `apps/picker-app/package.json`
- `apps/picker-app/app.config.ts`
- `apps/picker-app/eas.json`
- `apps/picker-app/tsconfig.json`
- `apps/picker-app/app/`
- `apps/picker-app/src/`
- `apps/rider-app/package.json`
- `apps/rider-app/app.config.ts`
- `apps/rider-app/eas.json`
- `apps/rider-app/tsconfig.json`
- `apps/rider-app/app/`
- `apps/rider-app/src/`
- `.github/workflows/mobile-release.yml`
- `.github/workflows/release-dry-run.yml`
- `scripts/repo/expo-gate.ts`
- `scripts/repo/release-dry-run.ts`
- `scripts/repo/observability-gate.ts`
- `scripts/repo/waiver-gate.ts`
- `scripts/launch/smoke.ts`
- `packages/release-manifest-schema/schemas/release-manifest.schema.json`
- `packages/release-manifest-schema/schemas/mobile-release-manifest.schema.json`
- `packages/release-manifest-schema/schemas/waiver.schema.json`
- `packages/release-manifest-schema/schemas/production-smoke-result.schema.json`
- `packages/release-manifest-schema/examples/release-manifest.valid.json`
- `packages/release-manifest-schema/examples/mobile-release-manifest.valid.json`
- `docs/release/waivers/.gitkeep`
- `docs/runbooks/release/emergency-waiver.md`
- `docs/runbooks/release/mobile-rollback.md`
- `infra/observability/repo-release-telemetry.schema.json`
- `infra/observability/repo-release-audit-event.schema.json`
- `infra/observability/mobile-release-dashboard.grafana.json`
- `infra/observability/release-candidates-dashboard.grafana.json`
- `infra/observability/repo-release-dashboard.grafana.json`
- `infra/observability/alerts/repo-release-alerts.yml`

## Tasks

- [ ] Scaffold the three canonical Expo app paths.
  - Use exactly `apps/customer-app`, `apps/picker-app`, and `apps/rider-app`.
  - Add `package.json`, `app.config.ts`, `eas.json`, `tsconfig.json`, `app/`, and `src/` for each app.
  - Package scripts must include `lint`, `typecheck`, `test`, `build`, `expo:doctor`, and `eas:validate`.
  - Expected result: `corepack pnpm --filter @zapna/customer-app expo:doctor` can run once dependencies are installed.

- [ ] Encode Expo SDK and New Architecture policy.
  - Target Expo SDK 56 stable train unless the Mobile release owner approves a later stable train.
  - Use React Native 0.85 and React 19.2 when lockfile support is confirmed.
  - Ensure `newArchEnabled: false` is absent from app config, generated config, fixtures, and active docs.
  - Reject legacy mobile packages and patterns listed in V2-001 unless an owner-approved waiver exists.

- [ ] Add EAS profiles and fail-closed production submission placeholders.
  - Each `eas.json` must include `development`, `preview`, and `production` profiles.
  - Record runtime-version policy, update-channel mapping, environment binding, source-map policy, and submit profile placeholders.
  - Production store submission remains blocked by BD-001.
  - Non-store EAS config/profile validation may pass before BD-001 is resolved.

- [ ] Implement `repo:expo`.
  - Validate app config, EAS profiles, runtime/channel mapping, public config secret policy, Expo dependency install policy, Expo Doctor evidence, and EAS development/preview evidence for native-module release readiness.
  - Reject Expo Go-only evidence as release-readiness evidence.
  - Emit gate-output JSON and mobile evidence artifacts.

- [ ] Define release and mobile manifest schemas.
  - Release manifest must include commit SHA, release candidate ID, artifacts, source contracts, approvals, rollback pointer, waivers, telemetry links, and creation timestamp.
  - Mobile manifest must include app ID, EAS project ID, profile, environment, platform, app version, build number/version code, runtime version, channel, build ID, update group ID, submit profile, store track, and rollback method.
  - Examples must validate against schemas.

- [ ] Implement release dry-run evidence.
  - `repo:release-dry-run` must produce schema-valid release manifest, CI evidence pointer, API client manifest pointer, SBOM pointer, waiver state, observability links, smoke links, and rollback pointer.
  - It must fail closed when artifact storage, telemetry, alert routes, smoke evidence, or rollback pointer are missing.
  - It must not promote or publish artifacts.

- [ ] Add waiver and rollback evidence flow.
  - Add emergency waiver schema and ledger validation under `docs/release/waivers/`.
  - Enforce max waiver duration: 24 hours for merge-blocking gate waiver and 4 hours for production emergency release path.
  - Require Release owner, SRE, Security owner, and Mobile release owner when `repo:expo` or store evidence is affected.
  - Add rollback verification that reads previous release manifest and checks artifact digests or S3 version IDs.

- [ ] Add observability release evidence.
  - Define telemetry and audit schemas for CI gates, release promotion, rollback, generated drift, secret scan hits, dependency blocks, Expo release blocks, waiver lifecycle, and branch-protection changes.
  - Add Grafana dashboard JSON and alert rules with owner, runbook, route, and suppression policy.
  - `repo:observability` must reject missing routes, missing runbooks, invalid audit payloads, or telemetry payloads containing secrets, PII, or app-store credentials.

## Verification Commands

```powershell
corepack pnpm --filter @zapna/customer-app expo:doctor
corepack pnpm --filter @zapna/picker-app expo:doctor
corepack pnpm --filter @zapna/rider-app expo:doctor
corepack pnpm repo:expo --report json
corepack pnpm repo:release-dry-run -- --candidate fixture-v2-001 --env staging --report json
corepack pnpm repo:waiver -- --ledger docs/release/waivers --report json
corepack pnpm repo:observability --report json
corepack pnpm launch:smoke -- --spec V2-001 --window fixture-v2-001 --env staging --mode rollback --actor-role role:release_owner --request-id fixture-rollback
corepack pnpm launch:smoke -- --spec V2-001 --window fixture-v2-001 --env staging --mode dashboard --actor-role role:release_owner --request-id fixture-dashboard
```

Expected output:

- `repo:expo` exits `0` for valid development/preview evidence and exits non-zero with `V2-001-POLICY-` or `EVIDENCE-` codes for runtime mismatch, public secrets, missing profiles, or Expo Go-only evidence.
- `repo:release-dry-run` emits schema-valid manifests without publishing or promoting.
- `repo:observability` validates dashboards, alerts, runbooks, routes, and audit-event fixtures.

## Acceptance Criteria

- [ ] Customer, picker, and rider Expo apps use canonical V2-001 paths and have local Expo config, EAS config, TypeScript config, route root, and pnpm scripts.
- [ ] `development`, `preview`, and `production` EAS profiles exist for every mobile app.
- [ ] Runtime-version and update-channel mappings are explicit and validated before EAS Update evidence is accepted.
- [ ] Production store submission remains blocked by BD-001.
- [ ] Release dry-run emits valid release and mobile manifests with hashes, EAS IDs or fixture evidence, waiver state, telemetry links, smoke links, and rollback pointer.
- [ ] Expired, unauthorized, incomplete, or missing mobile waivers fail dry-run.
- [ ] EAS runtime mismatch, Expo Go-only evidence, public secrets, missing rollback pointer, and missing alert route all fail closed.
- [ ] Observability schemas, dashboards, alerts, and audit payload fixtures validate and redact disallowed data.

## Blockers

- BD-001 must resolve Apple Developer and Google Play ownership, credential custody, tester/program requirements, submit profiles, and store-track settings before production store submission.
- Real EAS project IDs, bundle IDs/package names, credentials, and store tracks are required for production mobile evidence.
- Artifact Object Lock/GHCR storage and observability backend endpoints are needed before release dry-run can become production-blocking.
