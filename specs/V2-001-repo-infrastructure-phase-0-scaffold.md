spec_id: V2-001
title: V2-001: Repo Infrastructure and Release Engineering Baseline
contract_status: Repaired - Ready for Platform Implementation With Blocked Production Submission Decision
production_enablement_status: Not Applicable
source_v2_spec: canonical_self_after_repair
prior_sources: specs/01-repo-infra.md and the pre-repair V2-001 scaffold are evidence only
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-001: Repo Infrastructure and Release Engineering Baseline

## Status

Repaired - Ready for Platform Implementation With Blocked Production Submission Decision

This spec is the canonical V2-001 implementation contract for the repository, workspace, CI, generated-client, artifact-promotion, and release-gate baseline. It does not ship product behavior or domain APIs, and it is not a downstream production-launch approval. Production store submission remains blocked by BD-001 until the named owner resolves the app-store account decision.

Current V2 scope note: V2 current direction is strictly BYO ERP. ERPNext/Frappe/POSNext native connector, ERPNext migrations, Frappe app, and POSNext cashier flows are paused future scope unless a later accepted spec/ADR reopens them. V2-001 remains active for the repo baseline, but the current Phase 0 baseline must not require Frappe/POSNext scaffold, CI gates, runbooks, or production evidence.

## MVP Classification

MVP Core Foundation. V2-001 is the first implementation foundation for Wave 0/Wave 1 repo, CI, release, generated-client, and artifact gates. It is required before those gates become blocking, before production release candidates, and before downstream production enablement. It must not be read as a blocker for numbered-spec repair, OSS/vendor decision sections, or default-off fake-backed planning work that does not claim release readiness.

## Owner

Primary owner: Platform/SRE.

Required approvers:

- Release owner for artifact promotion and production deployment policy.
- Security owner for branch protection, secret scanning, dependency policy, and CODEOWNERS.
- Mobile release owner for Expo/EAS baseline.
- Backend owner for OpenAPI and generated client gates.
- Data owner for migration/backfill gates.

## Summary

V2-001 defines the repo baseline every later Zapna spec must build on:

- A single repository baseline with the Go modular core backend under `services/core` and pnpm-orchestrated TypeScript UI/client workspaces for Next.js, Expo, generated clients, BYO ERP docs/contracts, infra, docs, and scripts organized by stable ownership boundaries.
- GitHub Actions branch-protection gates for lint, typecheck, tests, OpenAPI drift, generated clients, migrations, security, dependency policy, specs, docs, Expo config, and release dry-runs.
- Generated TypeScript clients and query hooks from Huma v2-emitted OpenAPI 3.1 contracts, with checked-in generated output and CI drift detection.
- Expo app workspace replacement: customer, picker, and rider apps are Expo Router + React Native + TypeScript workspaces with EAS profiles, runtime-version policy, update channels, and store-release evidence.
- Immutable artifact promotion from commit SHA to preview, staging, and production without rebuilding between environments.
- Repo quality gates that prevent stale mobile framework terms, repeated scaffold filler, secret leaks, unmanaged dependencies, and broken release evidence from merging.

## Problem

The old Phase 0 repo scaffold recorded directories and a CI skeleton but did not define executable acceptance criteria, release ownership, generated-client freshness, artifact immutability, migration safety, Expo/EAS release behavior, or rollback evidence. It also preserved obsolete mobile workspace assumptions. Downstream specs cannot be implemented safely until the repository has one enforceable baseline for where code lives, how contracts generate clients, what CI must prove, and how artifacts move to production.

## Goals

- Define the authoritative workspace layout for `services/core` Go backend runtime, apps, packages, infra, docs, and release scripts, with Frappe/POSNext paths reserved only for future accepted native-connector scope.
- Replace the legacy mobile workspace with Expo Router, React Native, TypeScript, pnpm workspaces, and EAS release profiles.
- Require generated TypeScript API clients from Go/Huma-emitted OpenAPI 3.1 before web or Expo UI consumes backend APIs.
- Establish CI gates and branch protection required before downstream specs can merge.
- Establish immutable artifact promotion and release evidence bundles for the Go core backend, web, mobile, infra, migrations, and generated clients.
- Establish repo quality gates for forbidden terms, stale mobile terms, repeated scaffold filler, dependency policy, secret scanning, license policy, CODEOWNERS, and docs drift.
- Define rollout, rollback, and production smoke expectations that V2-023 consumes for launch readiness.

## Non-Goals

- Implementing Storefront API, Bridge, checkout, payments, inventory, catalog, notifications, auth, or any user-facing workflow.
- Defining domain tables or product state machines owned by V2-003, V2-004, V2-012, V2-024, V2-039, or later specs.
- Creating app-screen route inventories for customer, picker, rider, operator, owner, or admin apps. Those are owned by their app specs.
- Defining the feature flag rule engine. V2-001 only requires release-gate integration with V2-048.
- Requiring multi-region disaster recovery. Ordinary release rollback is in scope; regional DR remains owned by V2-054.

## Exact Dependencies

Upstream V2 dependencies: none.

Evidence sources:

- `report.md`
- `spec_inventory.md`
- `agent_findings/agent_0_spec_indexer.md` through `agent_findings/agent_9_spec_rewrite_architect.md`
- `specs_v2/_implementation_order.md`
- `specs_v2/_source_references.md`
- `specs_v2/_open_questions.md`
- `specs/01-repo-infra.md`
- Current V2-001 scaffold file

Downstream consumers:

- Wave 1: V2-004, V2-026, V2-048, V2-050, V2-051, V2-052, V2-029.
- Mobile/app release consumers: V2-010, V2-013, V2-015, V2-016, V2-030, V2-041.
- Launch/evidence consumer: V2-023.
- Every spec with migrations, generated clients, provider credentials, background workers, web builds, mobile builds, or production smoke tests.

Tooling dependencies to pin in repo files:

- Go 1.26.x backend toolchain pinned for `services/core`.
- Corepack-enabled pnpm workspace for JS/TS UI/client tooling, pinned through root `packageManager`.
- Node version pinned through `.node-version` or equivalent CI input for JS/TS UI/client tooling.
- TypeScript project references or package-level typecheck scripts for UI/client packages.
- GitHub Actions for CI and release dry-runs.
- Docker for local/CI integration services where feature specs require Postgres, Redis, provider fakes, or future accepted ERP/Frappe provenance fakes.
- Go backend libraries: `net/http` + chi, Huma v2 OpenAPI 3.1 emission, pgx/sqlc/goose for Postgres and migrations, and River for background jobs.
- OpenAPI 3.1 contract tooling and emitted contract snapshots.
- TypeScript OpenAPI client generation for web and Expo clients.
- Expo CLI/EAS CLI for mobile builds, updates, submits, and config validation.
- Secret scanner, dependency vulnerability scanner, license-policy scanner, and SBOM generator.

## Source and Provenance Contract

This file is the canonical V2-001 contract after repair. Earlier V2-001 scaffold text, old ADR mentions, `report.md`, `spec_inventory.md`, agent findings, and source-reference files are evidence only; they are not competing implementation sources. If any downstream spec, runbook, CI workflow, or release checklist conflicts with this file for repository baseline, gate names, artifact evidence, or release promotion, this file wins until V2-001 is superseded by an approved numbered amendment.

## OSS/vendor research and build-vs-fork decision

Research source: `specs/_oss_repository_research_addendum_2026-06-27.md`, `specs/_oss_repository_integration_report_2026-06-27.md`, `specs/_parallel_agent_delivery_playbook_2026-06-27.md`, and `specs/_spec_creation_governance.md`.

| Field | Decision |
|---|---|
| Problem area | Repo/toolchain/release CI gates, generated OpenAPI client pipeline, artifact signing, SBOM, dependency/license/security checks, and release evidence. |
| Searched repositories/packages/vendors | chi, Huma, goose, openapi-typescript, Gitleaks, OSV Scanner, Syft, Grype, Cosign, Licensee, actionlint, zizmor, gosec, Harden-Runner, and SLSA GitHub Generator from the 2026-06-27 reports. |
| Fork/adapt/build decision | Use small official or established tools as dependencies or CLI/CI gates. Do not fork a full platform for repo/release infrastructure. Keep every tool pinned, scanned, and wrapped by V2-001 gate output schemas. |
| License/legal/security approval | Required before blocking-mode adoption: license-policy pass, vulnerability scan, SBOM/provenance evidence, Security owner approval, and Release/SRE owner approval. |
| Abstraction boundary/wrapper requirement | CI scripts own invocation and normalize outputs into gate-result JSON; release manifests own artifact hashes, signatures, SBOM paths, and waiver links. |
| Rollback/replace plan | Start report-only, promote to blocking only after false-positive triage, and allow expiring evidence-only waivers. Failed or noisy tools can be demoted to report-only through the waiver/release-gate process without weakening secret, license, or artifact immutability requirements. |
| Test fixture/adaptation plan | Fake secret, vulnerable dependency, blocked license, unsigned artifact, bad workflow, unsafe Go pattern, and missing-provenance fixtures must prove the gates fail closed. |

## Versioned Toolchain and Runner Matrix

All versions below are exact baseline pins for the first implementation except the Expo mobile rows, which pin the approved SDK train and require lockfile-resolved package versions, Expo Doctor evidence, and Mobile release owner approval. Patch updates are allowed only through a PR that updates the source-of-truth config path, lockfile, generated fixtures, and compatibility evidence in the same change.

| Area | Exact Tool / Version | Source-of-Truth Config | Owner | Gates |
|---|---|---|---|---|
| Go backend runtime | Go `1.26.x` | `services/core/go.mod`, `services/core/go.sum`, `.go-version` or equivalent CI input | Backend/SRE | `repo:layout`, `repo:build`, `repo:test:unit`, `repo:test:integration` |
| Go HTTP and OpenAPI | standard library `net/http`, chi `v5`, Huma `v2` emitting OpenAPI 3.1 | `services/core/go.mod`, `services/core` OpenAPI emission command, emitted contract snapshot under `packages/api-contracts/openapi/` | Backend owner | `api:lint`, `api:generate`, `api:check-drift`, `api:compat` |
| Go data and worker stack | pgx `v5`, sqlc, goose, and River pinned in the Go module | `services/core/go.mod`, `services/core/sqlc.yaml`, `services/core/migrations/`, River worker config | Backend/Data owner | `db:migration:check`, `repo:test:integration`, `repo:build` |
| Node runtime for JS/TS tooling | Node.js `22.16.0` | `.node-version`, root `package.json` `engines.node` | Platform/SRE | `repo:layout`, JS/TS pnpm gates |
| Package manager | pnpm `10.12.1` through Corepack; root `packageManager` must be `pnpm@10.12.1` | root `package.json`, `pnpm-lock.yaml` | Platform/SRE | `repo:layout`, `repo:security` |
| TypeScript UI/client tooling | `typescript@5.8.3` | root `package.json`, `packages/tsconfig/` | Platform/Web/Mobile | `repo:typecheck` |
| Web app baseline | Next.js `15.5.21`, React `19.1.0`, React DOM `19.1.0` | app `package.json`, app framework config | Web/app owner | `repo:web`, `repo:build` |
| Expo mobile baseline | Expo SDK `56` stable train or later release-owner-approved stable SDK, React Native `0.85`, React `19.2`, Expo Router on the matching SDK train, React Native New Architecture required | app `package.json`, app `app.config.ts`, app `eas.json`, `pnpm-lock.yaml` | Mobile release owner | `repo:expo`, `repo:build` |
| EAS automation | EAS CLI pinned to the release-owner-approved stable version in root tooling; Expo package installed on the SDK `56` stable train using `npx expo install expo@^56.0.0 --fix` or the workspace-controlled Expo install wrapper | root `package.json`, `pnpm-lock.yaml`, `.github/workflows/mobile-release.yml` | Mobile release owner | `repo:expo` |
| OpenAPI lint | `@redocly/cli@1.34.5` with OpenAPI 3.1 ruleset | `packages/api-contracts/redocly.yaml`, emitted Huma OpenAPI output | Backend owner | `api:lint` |
| TypeScript client generation | `openapi-typescript@7.8.0`, `openapi-fetch@0.13.7` | `packages/api-client-ts/openapi-codegen.config.ts` | Backend/Web/Mobile | `api:generate`, `api:check-drift` |
| Query hooks | `@tanstack/react-query@5.80.7`; hooks generated only from `packages/api-client-ts/src/generated/` wrappers | `packages/api-client-ts/openapi-codegen.config.ts` | Backend/Web/Mobile | `api:check-drift`, `repo:lint` |
| JS/TS formatting and lint | `prettier@3.5.3`, `eslint@9.27.0`, `typescript-eslint@8.32.1` | `packages/eslint-config-zapna/`, root Prettier config | Platform/Web/Mobile | `repo:format`, `repo:lint` |
| JS/TS unit and web smoke tests | `vitest@3.2.7`, `playwright@1.55.1` for web smoke | root/package `package.json`, package test configs | Web/Mobile/Package owners | `repo:test:unit`, `repo:test:integration` |
| Python/Frappe future reference | Paused future native ERPNext/Frappe/POSNext scope only; no current Phase 0 pin required | future accepted spec/ADR only | Future ERP owner/Data owner | Not required in current Phase 0 baseline |
| Docker services | Docker Engine `27.5.1`, Docker Compose `2.32.4`, Postgres `16.8`, Redis `7.4.2` for fixtures only | `.github/ci/services.lock.json`, `docker-compose.ci.yml` | Platform/SRE | `repo:test:integration` |
| CI runner | GitHub-hosted `ubuntu-24.04` plus container image `ghcr.io/zapna/ci-go-node:2026.06.15` pinned by digest | `.github/ci/runner-images.lock.json` | Platform/SRE | all GitHub Actions gates |
| Secret scanning | `gitleaks@8.27.2` with Zapna ruleset | `.gitleaks.toml`, `docs/runbooks/security/secret-rotation.md` | Security owner | `repo:security` |
| Dependency vulnerability | `osv-scanner@2.0.2`; audit-only pnpm `11.4.0` compatibility runner authorized below | `security/osv-scanner.toml`, `security/scanner-policy.json`, `docs/release/dependency-policy.schema.json` | Security owner | `repo:security` |
| License policy | `licensee@9.18.0` plus repository allow/deny policy | `security/license-policy.json` | Security owner | `repo:security` |
| SBOM and image scan | `syft@1.25.0`, `grype@0.92.0`, `cosign@2.4.3` | `security/sbom.yml`, `security/grype.yml`, `infra/cosign-policy.yml` | Security/SRE | `repo:security`, `repo:release-dry-run` |
| Observability schema | OpenTelemetry semantic conventions `1.32.0`; Prometheus metric naming | `infra/observability/repo-release-telemetry.schema.json` | Platform/SRE | `repo:observability` |

The runner image lock file must include image name, immutable digest, build date, base image digest, installed tool versions, and owner approval. A tag without digest is non-compliant and must fail `repo:layout`.

### 2026-07-16 pnpm audit-only compatibility amendment

npm retired both legacy audit endpoints used by every pnpm 10.x release. The
authoritative pnpm blocker is
[pnpm/pnpm#11265](https://github.com/pnpm/pnpm/issues/11265); pnpm 11 uses npm's
replacement bulk-advisory endpoint.

V2-001 authorizes exactly this compatibility command:

```text
corepack pnpm@11.4.0 --pm-on-fail=ignore audit --json
```

This is an audit-only scanner runner. It may perform no install, lockfile
update, dependency change, lifecycle script, build, typecheck, workspace
command, or other mutation. It must not use `--ignore-registry-errors`. Root
`packageManager`, `pnpm-lock.yaml` authority, installs, scripts, builds,
typechecks, and every non-audit pnpm invocation remain pnpm `10.12.1`.

Platform/SRE owns the compatibility runner and Security owns its scanner
approval. They review it at each pnpm baseline update and at least quarterly.
Remove this exception when an approved V2-001 amendment moves the repository
package manager to a bulk-advisory-capable version, or when a supported
pnpm 10.12.1 audit path is restored and verified.

Required compatibility evidence is: the exact command and JSON artifact,
successful bulk-endpoint execution, unchanged root `packageManager`, unchanged
workspace manifest and lockfile, an exact scanner-policy/runtime match, and
tests proving pnpm 11 cannot acquire install or mutation verbs.

## Package and App Baseline

- Package names must use `@zapna/<directory-name>` for JS/TS packages and app workspaces. The Go core backend is a Go module under `services/core`, not a required TypeScript package. Private Frappe app naming under `frappe-apps/*` is future-only and applies only if a later accepted spec/ADR reopens native ERPNext/Frappe/POSNext scope.
- Every JS/TS `package.json` must include `name`, `version`, `private`, `type`, `owner`, `scripts.lint`, `scripts.typecheck`, `scripts.test`, and `scripts.build` unless the Package Type Matrix explicitly exempts the package.
- Web apps use the Next.js baseline from the toolchain matrix. A different web framework requires a numbered spec amendment and Platform/Web approval before the app path can pass `repo:web`.
- Package manifests must not declare floating versions for baseline tools. Ranges are allowed for non-baseline libraries only when the lockfile and dependency policy record the resolved version.
- Mobile app packages must target the Expo SDK 56 stable train unless the Mobile release owner approves a later stable SDK train in the same PR as the lockfile, config, Expo Doctor output, EAS development/preview validation evidence, and compatibility notes. Expo SDK 55 and later require the React Native New Architecture; `newArchEnabled: false` is forbidden in app config, generated config, fixtures, and docs that define active runtime behavior.
- Expo SDK modules and Expo-managed third-party native modules must be installed through `npx expo install` or a workspace-controlled command that delegates to Expo's install/dependency validation behavior and records the resolved lockfile. Manual package-manager installs for Expo SDK modules are non-compliant unless the dependency policy names an owner-approved exception.
- Mobile internal distribution cannot rely on Expo Go as release-readiness evidence. Expo Go may be used only for exploratory JavaScript/UI checks. Native-module, permissions, config-plugin, Sentry, runtime-version, update-channel, and release-readiness validation require EAS `development` and `preview` builds before production-profile or store-submission evidence is accepted.
- Mobile dependency hardening gates must fail for unapproved legacy packages or patterns: `expo-background-fetch`, `expo-barcode-scanner`, `sentry-expo`, `react-native-fs`, `newArchEnabled: false`, unapproved `@react-native-async-storage/async-storage` use, and legacy `expo-file-system` APIs or `expo-file-system/legacy` imports outside an owner-approved adapter. New media work must use `expo-video` and/or `expo-audio`; `expo-av` is avoided for new media work and may be kept or added only with an accepted owner waiver tied to a migration plan.

## Source of Truth, Read Paths, and Write Paths

| Domain | Source of Truth | Read Path | Write Path | Audit / Support Visibility |
|---|---|---|---|---|
| Workspace layout | `services/core/go.mod`, `pnpm-workspace.yaml`, root `package.json`, Workspace Layout Contract in this spec | `corepack pnpm repo:layout --report json` | PR modifying workspace/config files | CI evidence, CODEOWNERS review |
| Tool versions | Toolchain matrix plus repo lock/config files named above | `corepack pnpm repo:toolchain --report json` | PR updating config, lockfile, fixtures, and expected outputs | `repo.toolchain_changed` audit event |
| Branch protection | `.github/rulesets/v2-001-branch-protection.json` | `corepack pnpm github:rulesets:verify` | PR plus SRE and Security approval; applied by release automation | `branch_protection.changed` audit event and ruleset snapshot |
| Gate inventory | Authoritative Gate Inventory in this spec and `.github/workflows/repo-baseline.yml` | CI status checks and `ci-evidence.json` | PR modifying workflow and schema fixtures | CI dashboard and release evidence |
| Generated clients | Huma v2 OpenAPI 3.1 emission from `services/core`, `packages/api-contracts/openapi/`, `packages/api-client-ts/src/generated/`, and manifest | package import and `api:check-drift` | Huma emission plus `api:generate` in PR, committed source and output together | `repo.generated_drift_detected` audit event |
| Release artifacts | GHCR digests and AWS S3 Object Lock release bucket paths in Artifact Storage section | release manifest and artifact registry/object store | release workflow only; no human overwrite path | Release dashboard, immutable manifest |
| Waivers and allowlists | `docs/release/waivers/*.json`, `docs/release/spec-lint-allowlist.json` | `repo:security`, `repo:spec`, `repo:release-dry-run` | PR or emergency waiver workflow with required approvers | `waiver.created`, `waiver.expired`, `waiver.revoked` |
| Telemetry dashboards and alerts | `infra/observability/repo-release-*` | Grafana/Prometheus and CI summary links | PR modifying dashboard/alert IaC | Alertmanager/PagerDuty history |

V2-001 state changes are repository or release-system mutations only. There are no customer or merchant data writes in this spec.

## Branch Protection Source of Truth

Protected branches are `main` and `release/*`. The only source of truth for required checks, dismissal rules, bypass restrictions, and rollout state is `.github/rulesets/v2-001-branch-protection.json`; manual GitHub UI changes must be detected and reverted by `corepack pnpm github:rulesets:verify`.

Required branch-protection status checks:

| Status Check Name | Gate | Required On `main` | Required On `release/*` | Notes |
|---|---|---|---|---|
| `repo-layout` | `repo:layout` | Yes | Yes | Includes workspace, package manifests, CODEOWNERS, runner lock. |
| `repo-format` | `repo:format` | Yes | Yes | Required for changed supported files. |
| `repo-lint` | `repo:lint` | Yes | Yes | Includes direct transport and import policy. |
| `repo-typecheck` | `repo:typecheck` | Yes | Yes | All affected JS/TS UI/client workspaces; full run fallback. |
| `repo-test-unit` | `repo:test:unit` | Yes | Yes | Deterministic seeds recorded. |
| `repo-test-integration` | `repo:test:integration` | Yes when affected | Yes | Full release integration before promotion. |
| `api-lint` | `api:lint` | Yes when API affected | Yes | Required for OpenAPI changes and release. |
| `api-check-drift` | `api:check-drift` | Yes when API/generated affected | Yes | Blocks stale generated client output. |
| `api-compat` | `api:compat` | Yes when API affected | Yes | Breaking changes require V2-050 evidence. |
| `db-migration-check` | `db:migration:check` | Yes when migration affected | Yes | Release always checks migration manifest state. |
| `repo-security` | `repo:security` | Yes | Yes | Secrets, dependencies, licenses, SBOM. |
| `repo-spec` | `repo:spec` | Yes when specs/docs affected | Yes | Blocks unresolved local blockers hidden by text. |
| `repo-docs` | `repo:docs` | Yes when docs affected | Yes | Generated docs/index drift. |
| `repo-expo` | `repo:expo` | Yes when mobile affected | Yes for mobile release | EAS config, runtime/channel, no public secrets. |
| `repo-build` | `repo:build` | Yes when buildable package affected | Yes | Artifact build checks. |
| `repo-observability` | `repo:observability` | Yes when telemetry config affected | Yes | Metric/audit/dashboard schema validation. |
| `repo-release-dry-run` | `repo:release-dry-run` | No for ordinary PR | Yes | Required before staging/production promotion. |

Branch-protection rollout starts in report-only mode for one complete CI run, then becomes blocking after zero P0/P1 false positives and Platform, SRE, Security, and Release owner sign-off. Rollback for an incorrectly blocking gate is not a manual weakening in the GitHub UI; it is a PR reverting the ruleset/workflow change or an emergency waiver under the Emergency Waiver/Release Operations section. Every apply, rollback, or emergency bypass records `branch_protection.changed` with actor, approvers, previous ruleset hash, new ruleset hash, reason, expiry if temporary, and verification command output.

## Artifact Storage and Promotion Source of Truth

| Artifact Type | Authoritative Provider and Path | Immutability Control | Retention | Verification |
|---|---|---|---|---|
| Service/container images | GHCR `ghcr.io/zapna/<service>@sha256:<digest>` | Digest address only; mutable tags are never promotion source | 180 days minimum after superseded | `cosign verify`, digest match in `release-manifest.json` |
| Web build bundles | AWS S3 Object Lock bucket `zapna-release-artifacts`, prefix `v2/release/<commit_sha>/<candidate_id>/web/<app>/` | S3 versioning plus Object Lock compliance mode | 180 days minimum | SHA-256 in manifest and object metadata |
| Generated client package | AWS S3 Object Lock prefix `v2/release/<commit_sha>/<candidate_id>/packages/api-client-ts/` and checked-in generated source | Object Lock compliance mode; no overwrite under same candidate | Checked-in source plus 180 days release object | Manifest source hash and generated file hash |
| Release, CI, migration, mobile, dependency, waiver manifests | AWS S3 Object Lock prefix `v2/release/<commit_sha>/<candidate_id>/manifests/` | Append-only candidate record; correction requires new candidate or manifest amendment entry | 180 days minimum unless V2-052 extends | JSON schema validation and manifest hash |
| SBOM and scan reports | AWS S3 Object Lock prefix `v2/release/<commit_sha>/<candidate_id>/security/` | Object Lock compliance mode | 180 days minimum | Syft/Grype output hash and scanner version |
| Mobile build/update evidence | EAS build/update IDs plus manifest copy in Object Lock bucket | EAS IDs are external references; manifest copy is immutable | 180 days minimum | EAS ID, runtime version, channel, artifact hash where available |
| Migration bundle | AWS S3 Object Lock prefix `v2/release/<commit_sha>/<candidate_id>/migrations/` | Object Lock compliance mode | 180 days minimum | Migration manifest hash and preflight output |

Promotion consumes only artifact digests, S3 version IDs, EAS IDs, and manifest hashes recorded in the release manifest. If an artifact, registry digest, or Object Lock object version is unavailable, staging and production promotion must fail closed. Recovery uses the previous closed release manifest and recorded rollback pointer; rebuilding the same commit is allowed only as a new candidate with a new candidate ID and new evidence.

## Actors

| Actor | Responsibilities | Must Not Do |
|---|---|---|
| Platform engineer | Maintains workspace scripts, CI workflows, release manifests, artifact promotion, and repo quality gates. | Bypass branch protection or manually promote rebuilt artifacts. |
| Release manager | Approves preview -> staging -> production promotion, verifies release evidence, and owns rollback decisions. | Promote without manifest, artifact hashes, smoke evidence, and rollback pointer. |
| Backend engineer | Owns `services/core`, Go module/toolchain, Huma OpenAPI emission, pgx/sqlc/goose migrations, River workers, service build artifacts, and generated client compatibility. | Merge API changes without regenerated clients and contract tests. |
| Mobile release owner | Owns Expo app configs, EAS profiles, runtime versions, update channels, store-track evidence, and mobile release rollback notes. | Publish incompatible updates to production channels or store secrets in public config. |
| Web/app engineer | Consumes generated clients and shared packages from pnpm workspaces. | Call backend transport directly from UI code outside approved adapters. |
| Security reviewer | Owns CODEOWNERS, secret/dependency/license policy, permission-matrix lint, and protected branch settings. | Approve broad exceptions without expiry and audit reason. |
| CI system | Runs deterministic checks, builds artifacts, records evidence, blocks merges and promotions. | Use mutable environment state as proof of release contents. |
| EAS service | Builds/submits mobile binaries and publishes compatible updates from approved profiles. | Receive source-controlled secrets or publish to unapproved channels. |

## Feature-Specific Journeys

### Journey 1 - New service or app lands in the repo

1. Engineer creates files under the owning directory listed in Workspace Layout.
2. For JS/TS app or package workspaces, the engineer adds package scripts for lint, typecheck, test, and build. For Go backend work, the engineer updates `services/core` module metadata and repo script wiring for build, test, OpenAPI emission, migrations, and workers.
3. `corepack pnpm repo:layout` verifies path ownership, package naming where applicable, Go module metadata, required manifests, and forbidden legacy mobile workspace files.
4. CI blocks the PR if a JS/TS package is not included in pnpm workspaces, a Go service lacks module/build metadata, CODEOWNERS coverage is missing, required scripts/checks are absent, or a dependency lacks policy classification.

### Journey 2 - Backend API change generates web and Expo clients

1. Backend engineer changes Huma v2 route/schema definitions in `services/core` or contract fixtures under `packages/api-contracts/openapi/`.
2. `corepack pnpm api:lint` validates emitted OpenAPI 3.1, stable error envelopes, auth metadata, idempotency metadata, pagination metadata where relevant, and version tags.
3. `corepack pnpm api:generate` emits the Huma OpenAPI snapshot and writes TypeScript client output under `packages/api-client-ts/src/generated/`.
4. `corepack pnpm api:check-drift` fails if generated output or contract snapshots differ from the committed state.
5. Web and Expo packages import only `@zapna/api-client-ts` or approved repository adapters.

### Journey 3 - Expo app release candidate is built

1. Mobile release owner runs the app-specific EAS config validation for `development`, `preview`, and `production` profiles.
2. CI verifies each Expo app has `app.config.ts`, `eas.json`, Expo Router route root, TypeScript config, runtime-version policy, update channel mapping, Sentry/source-map policy, and no public secrets.
3. EAS build runs non-interactively from CI after project IDs, bundle IDs/package names, credentials, and environment variables are configured outside source.
4. Release manifest records EAS build IDs, update group IDs where present, runtime versions, channels, app versions, build numbers/version codes, artifact hashes, and store-track target.
5. Production update rollout is blocked unless runtime compatibility, rollback instructions, and mobile smoke evidence are present.

### Journey 4 - Release artifact is promoted

1. CI creates immutable artifacts for a commit SHA: service image digests, web build artifact, generated-client package, migration bundle, SBOM, release manifest, and mobile build/update IDs if applicable.
2. Preview deployment consumes those exact artifacts and records smoke evidence.
3. Staging promotion reuses the same artifact identifiers; any rebuild starts a new release candidate.
4. Production promotion requires release owner approval, successful staging smoke, open rollback pointer, no expired waivers, and no P0/P1 alert from the release baseline.
5. Post-production smoke verifies health, readiness, metrics endpoint, schema version, generated client version, one denied permission check from a synthetic tenant fixture, rollback flag reachability, and dashboard/alert routing.

### Journey 5 - Release fails after promotion

1. Release manager marks the release manifest `rollback_started`.
2. Go core backend and web artifacts roll back to the previous recorded artifact digest where data shape permits.
3. Data changes follow the migration manifest: reversible migrations may roll back; irreversible migrations require forward-fix with feature flags disabled and writers paused.
4. EAS updates roll back by channel rollback or republish strategy. Binary rollback halts staged rollout or submits a new binary; it is not treated as instant.
5. CI and observability record rollback result, failed gate, owner, root-cause link, and recovery verification.

## Functional Requirements

- FR-001: The repository must pin Go 1.26.x for `services/core`; the root JS/TS workspace must be pnpm-based and root `package.json` must pin `packageManager`, Node engines, and canonical scripts listed in CI Gate Matrix.
- FR-002: `pnpm-workspace.yaml` must include JS/TS workspace families `apps/*`, `packages/*`, `tools/*`, and any additional JS/TS package family added by an approved spec. It must not require `services/core` to be a TypeScript package workspace.
- FR-003: The repo must not require a separate mobile workspace manager for Expo apps; customer, picker, and rider apps must be pnpm packages.
- FR-004: The required top-level directories are `apps/`, `services/`, `packages/`, `infra/`, `docs/`, `scripts/`, `tools/`, `.github/`, and `.claude/`. `frappe-apps/` is reserved future scope and is not required for the current Phase 0 baseline.
- FR-005: `apps/customer-app`, `apps/picker-app`, and `apps/rider-app` must be Expo Router + React Native + TypeScript packages on the approved Expo SDK 56-or-later stable train with app-local `app.config.ts`, `eas.json`, `tsconfig.json`, `app/`, and `src/`.
- FR-006: Web surfaces must live under `apps/*` as package-scoped applications; every app must declare an owner, route inventory stub, build script, test script, and generated-client usage policy before feature routes are added.
- FR-007: The active backend runtime must live under `services/core` as a Go module using Go 1.26.x, `net/http` + chi, Huma v2 OpenAPI 3.1 emission, pgx/sqlc/goose, and River. It must declare build, test, OpenAPI/event contract ownership, environment manifest, health/readiness behavior, deployment artifact type, migration boundaries, and worker boundaries. Additional backend services require a later accepted spec/ADR.
- FR-008: If a later accepted spec/ADR reopens native ERPNext/Frappe/POSNext scope, Frappe/Python apps must live under `frappe-apps/*` and declare Python environment management, test entrypoint, migration/patch entrypoint, and bench/dev dependency boundary. No current Phase 0 package, migration, or bench gate is required.
- FR-009: Shared packages must live under `packages/*`; approved baseline packages are `api-contracts`, `api-client-ts`, `design-tokens`, `ui-rn`, `ui-web`, `feature-flags-ts`, `eslint-config-zapna`, `tsconfig`, `test-utils`, and `release-manifest-schema`.
- FR-010: `packages/api-contracts` stores the Huma-emitted OpenAPI 3.1 contract snapshots and contract fixtures; generated clients must not be hand-edited.
- FR-011: `packages/api-client-ts` must be generated from OpenAPI and must compile before any UI/client package depending on it can pass CI.
- FR-012: UI packages and app packages must consume generated clients or approved repository adapters; direct ad hoc HTTP transport in components is blocked by lint.
- FR-013: `packages/design-tokens` must generate web and React Native outputs from one token source and must run accessibility contrast checks where token pairs are declared.
- FR-014: CI must fail if generated files differ from committed output for Huma-emitted OpenAPI snapshots, API clients, design-token outputs, event-schema snapshots, release-manifest schemas, or docs indexes declared as generated.
- FR-015: Every required package, app, and service path must be covered by CODEOWNERS before merge.
- FR-016: Every Go module dependency and JS/TS dependency must be classified as runtime, dev-only, build-only, test-only, or reference-only in the dependency policy artifact before merge.
- FR-017: CI must block known secret patterns, committed environment files with real values, private keys, provider credentials, EAS token values, app-store credentials, payment credentials, and raw production data fixtures.
- FR-018: CI must block stale mobile framework terms and repeated V2 scaffold filler in implementation specs unless the match is listed in an allowlist file with owner, reason, expiry, and target file.
- FR-019: Branch protection must require all blocking CI gates in this spec for merges to protected branches.
- FR-020: Release artifacts must be immutable and identified by commit SHA plus content hash or provider artifact ID.
- FR-021: Promotion from preview to staging to production must use the same artifact identifiers; rebuilding between environments creates a new release candidate.
- FR-022: Each release candidate must produce `release-manifest.json`, `ci-evidence.json`, `sbom.*`, `openapi-client-manifest.json`, and, where relevant, `migration-manifest.json` and `mobile-release-manifest.json`.
- FR-023: The migration baseline must require expand/backfill/contract phases, no destructive schema change in the same release as a writer change, resumable backfills, RLS verification, and rollback or forward-fix instructions.
- FR-024: Expo release baseline must require `development`, `preview`, and `production` EAS build profiles, environment binding per profile, runtime-version strategy, update-channel mapping, submit profiles, and non-interactive CI usage.
- FR-025: Production enablement of any downstream feature must include release smoke evidence tied to the release manifest.
- FR-026: Waivers for CI or release gates must include owner, approver, reason, affected gate, expiry date, compensating control, and issue link; expired waivers block promotion.
- FR-027: Baseline Go toolchain versions, Go backend library pins, runner image digest, scanner versions, OpenAPI generator versions, Expo/EAS versions, and config paths must match the Versioned Toolchain and Runner Matrix. Python/Frappe boundaries are future-only until reopened by an accepted spec/ADR.
- FR-028: Branch protection for `main` and `release/*` must be generated from `.github/rulesets/v2-001-branch-protection.json`, require the exact status-check names in this spec, and fail verification on out-of-band UI drift.
- FR-029: Every blocking gate must emit `gate-output.schema.json` before exit and use the standard exit-code and error-message contract.
- FR-030: Affected-change detection must follow the deterministic matrix in this spec and default to the full gate set whenever the detector cannot prove a smaller safe set.
- FR-031: Release artifacts must be stored only by GHCR digest or AWS S3 Object Lock object version as defined in Artifact Storage and Promotion Source of Truth.
- FR-032: Observability dashboards, alerts, metric payloads, and audit events must be managed from the paths in Observability Contract and must identify producer, consumer, schema, owner, privacy class, and runbook route.
- FR-033: Emergency waivers and emergency releases must use the Emergency Waiver/Release Operations contract, including approvers, duration, audit events, rollback verification, monitoring, and post-event review.
- FR-034: Production store submission and production mobile rollout must remain blocked until BD-001 is resolved.
- FR-035: Expo gates must reject `newArchEnabled: false`, stale SDK 53 active-baseline pins, and unapproved mobile legacy packages or patterns named in the Package and App Baseline.
- FR-036: Expo gates must require `npx expo install` or the workspace-controlled Expo install command for Expo SDK module changes, Expo Doctor/dependency validation before internal distribution, and EAS `development` plus `preview` build evidence for native-module validation. Expo Go output alone is not release-readiness evidence.

## Non-Functional Requirements

- CI fast-path PR gates for docs/spec/package-only changes should complete within 15 minutes at p95 once caches are warm; full integration/release dry-run gates may run separately but must report before protected-branch merge when affected.
- Generated outputs must be deterministic across local developer machines and CI for the pinned tool versions.
- Release manifest creation must be reproducible from the commit SHA and CI run metadata.
- Protected branch settings must not be weaker than the required CI gate list in this spec.
- All CI logs and artifacts must redact secrets, tokens, signing credentials, production PII, and app-store credentials.
- Build caches must never be the only copy of a release artifact.
- CI and release evidence must be retained for at least 180 days unless V2-052 sets a longer retention class.
- Release gates must fail closed when required evidence is missing, stale, expired, or not tied to the current commit SHA.

## Workspace Layout Contract

| Path | Owner | Purpose | Required Baseline Files | Gate |
|---|---|---|---|---|
| `apps/customer-app/` | Mobile | Expo customer app package. | `package.json`, `app.config.ts`, `eas.json`, `tsconfig.json`, `app/`, `src/` | `repo:expo` |
| `apps/picker-app/` | Mobile | Expo picker app package. | `package.json`, `app.config.ts`, `eas.json`, `tsconfig.json`, `app/`, `src/` | `repo:expo` |
| `apps/rider-app/` | Mobile | Expo rider app package. | `package.json`, `app.config.ts`, `eas.json`, `tsconfig.json`, `app/`, `src/` | `repo:expo` |
| `apps/operator-dashboard/` | Web/Ops | Store operations dashboard. | `package.json`, app framework config, `src/` or route root, test config | `repo:web` |
| `apps/admin-dashboard/` | Web/Platform | Platform admin surface. | `package.json`, app framework config, route root, test config | `repo:web` |
| `apps/onboarding-wizard/` | Web/Ops | Assisted onboarding surface. | `package.json`, app framework config, route root, test config | `repo:web` |
| `apps/owner-portal/` | Web/Product | Owner-facing portal, if active. | `package.json`, app framework config, route root, test config | `repo:web` |
| `apps/customer-web/` | Web/Product | Customer web surface, if active. | `package.json`, app framework config, route root, test config | `repo:web` |
| `services/core/` | Backend | Go modular core for HTTP APIs, domain modules, migrations, and River workers. | `go.mod`, `go.sum`, service manifest, Huma OpenAPI emission command, sqlc config, goose migrations, River worker config, env manifest, health/readiness contract | `repo:service` |
| `frappe-apps/connector_app/` | Future ERP | Paused future native ERPNext/Frappe connector app. Not required for the current Phase 0 baseline. | Future accepted spec/ADR must define Python env config, tests, patch/migration entrypoint | No current gate |
| `frappe-apps/posnext_quickmart/` | Future POS | Paused future POSNext extension app. Not required for the current Phase 0 baseline. | Future accepted spec/ADR must define Python env config, tests, patch/migration entrypoint | No current gate |
| `packages/api-contracts/` | Backend/UI Clients | Huma-emitted OpenAPI/event schema snapshots and contract fixtures. | source schemas, lint config, version manifest | `api:lint` |
| `packages/api-client-ts/` | UI Clients | Generated TypeScript clients/hooks. | generated output, package manifest, typecheck | `api:check-drift` |
| `packages/design-tokens/` | Design/Web/Mobile | Cross-platform tokens. | token source, generated outputs, contrast tests | `tokens:check-drift` |
| `packages/ui-rn/` | Mobile | Shared React Native UI primitives. | package manifest, test config, token import policy | `repo:ui` |
| `packages/ui-web/` | Web | Shared web UI primitives. | package manifest, test config, token import policy | `repo:ui` |
| `packages/feature-flags-ts/` | Platform/App | Feature flag TS client/evaluator integration. | package manifest, parity tests, version manifest | `flags:contract` |
| `infra/` | SRE | IaC, deployment config, environment manifests. | owner README, validation scripts, policy config | `repo:infra` |
| `docs/` | All | Specs, runbooks, release evidence docs. | index, templates, spec lint config | `repo:docs` |
| `scripts/` | Platform | Human-invoked scripts. | shell/PowerShell parity where required, README, tests where non-trivial | `repo:scripts` |
| `tools/` | Platform | Repo tooling packages. | package manifests, tests, docs | `repo:tools` |

## Data Model

V2-001 introduces repository and release artifacts, not production database tables.

| Artifact | Location | Required Fields | Producer | Consumer | Retention |
|---|---|---|---|---|---|
| Release manifest | AWS S3 Object Lock `s3://zapna-release-artifacts/v2/release/<commit_sha>/<candidate_id>/manifests/release-manifest.json`; schema `packages/release-manifest-schema/schemas/release-manifest.schema.json` | `schema_version`, `release_candidate_id`, `commit_sha`, `branch`, `ci_run_id`, `artifacts[]`, `source_contracts[]`, `approvals[]`, `rollback_pointer`, `waivers[]`, `telemetry_links[]`, `created_at` | `repo:release-dry-run` and release workflow | Release manager, SRE, V2-023 | 180 days minimum |
| CI evidence | AWS S3 Object Lock manifest path plus GitHub Actions summary; schema `packages/release-manifest-schema/schemas/ci-evidence.schema.json` | `gate_id`, `status_check_name`, `command`, `exit_code`, `status`, `start/end`, `duration`, `artifact_url`, `owner`, `retry_count`, `waiver_id`, `correlation_id` | GitHub Actions | Branch protection, release manifest, support | 180 days minimum |
| API client manifest | `packages/api-client-ts/openapi-client-manifest.json`; release copy in Object Lock bucket | OpenAPI source hashes, generator name/version, output package version, generated file hashes, commit SHA, compatibility snapshot hash, query-hook framework version | `api:generate` | Web/Expo packages, CI drift gate | Checked in plus 180 day release copy |
| Mobile release manifest | AWS S3 Object Lock manifest path; schema `packages/release-manifest-schema/schemas/mobile-release-manifest.schema.json` | app id, EAS project ID, profile, environment, platform, app version, build number/version code, runtime version, channel, build ID, update group ID, submit profile, store track, rollback method | EAS CI workflow | Mobile release owner, V2-023 | 180 days minimum |
| Migration manifest | AWS S3 Object Lock manifest path; schema `packages/release-manifest-schema/schemas/migration-manifest.schema.json` | migration ID, owning spec, phase, preflight query, lock budget, backfill cursor policy, RLS verification, rollback/forward-fix action, writer pause plan | Go core migration workflow | Data owner, SRE | 180 days minimum |
| Dependency policy | `docs/release/dependency-policy.json`; schema `docs/release/dependency-policy.schema.json` | package, version/range, resolved version, owner, type, license, risk, approved use, review date, renewal date | Platform/Security | Dependency scanner | Checked in |
| Waiver ledger | `docs/release/waivers/*.json`; schema `docs/release/waiver.schema.json` | waiver ID, gate, owner, approver, reason, expiry in UTC, compensating control, issue link, rollback check, post-event review link | Release manager | CI and release workflow | 180 days after expiry |
| Spec lint allowlist | `docs/release/spec-lint-allowlist.json`; schema `docs/release/spec-lint-allowlist.schema.json` | matcher type, target file, literal or glob pattern, owner, reviewer, reason, evidence-only flag, expiry in UTC | Platform/Security | `repo:spec` | Checked in; expired entries fail |

## API Contract

V2-001 introduces no customer-facing HTTP API. It defines the contract for API artifacts and generated clients:

| Contract | Requirement | Gate |
|---|---|---|
| OpenAPI version | Huma v2 emission from `services/core` must produce OpenAPI 3.1 snapshots with stable operation IDs, auth requirements, error schema refs, version tag, and owner metadata. | `api:lint` |
| Error envelope | Shared error schema must include stable machine code, human-safe message key, correlation ID, and details object with no secrets. | `api:lint` |
| Generated client | TypeScript client output must be generated by the pinned generator and committed under `packages/api-client-ts/src/generated/`. | `api:generate`, `api:check-drift` |
| UI transport | Web and Expo app components must use generated client functions or package-level repositories; direct component-level transport is blocked. | `repo:lint` |
| Compatibility | Breaking API changes must be rejected unless the owning spec and V2-050 define versioning, deprecation, client migration, and forced-upgrade behavior. | `api:compat` |

## Manifest, Schema, and Gate Output Contracts

Machine-readable schemas and examples are required before a gate can become blocking.

| Contract | Schema Path | Example Path | Fixture Expected Output | Producer | Consumer |
|---|---|---|---|---|---|
| Release manifest | `packages/release-manifest-schema/schemas/release-manifest.schema.json` | `packages/release-manifest-schema/examples/release-manifest.valid.json` | `packages/release-manifest-schema/fixtures/release-manifest/expected.json` | `repo:release-dry-run` | Release workflow, V2-023 |
| CI evidence | `packages/release-manifest-schema/schemas/ci-evidence.schema.json` | `packages/release-manifest-schema/examples/ci-evidence.valid.json` | `packages/release-manifest-schema/fixtures/ci-evidence/expected.json` | GitHub Actions | Branch protection, release manifest |
| API client manifest | `packages/release-manifest-schema/schemas/openapi-client-manifest.schema.json` | `packages/release-manifest-schema/examples/openapi-client-manifest.valid.json` | `packages/release-manifest-schema/fixtures/api-client/expected.json` | `api:generate` | `api:check-drift`, app packages |
| Mobile release manifest | `packages/release-manifest-schema/schemas/mobile-release-manifest.schema.json` | `packages/release-manifest-schema/examples/mobile-release-manifest.valid.json` | `packages/release-manifest-schema/fixtures/mobile-release/expected.json` | EAS CI workflow | Mobile release owner, V2-023 |
| Migration manifest | `packages/release-manifest-schema/schemas/migration-manifest.schema.json` | `packages/release-manifest-schema/examples/migration-manifest.valid.json` | `packages/release-manifest-schema/fixtures/migration/expected.json` | service migration workflow | Data owner, SRE |
| Dependency policy | `docs/release/dependency-policy.schema.json` | `docs/release/examples/dependency-policy.valid.json` | `docs/release/fixtures/dependency-policy/expected.json` | Platform/Security | `repo:security` |
| Waiver ledger | `docs/release/waiver.schema.json` | `docs/release/examples/waiver.valid.json` | `docs/release/fixtures/waiver/expected.json` | Release manager | CI and release workflow |
| Gate output | `packages/release-manifest-schema/schemas/gate-output.schema.json` | `packages/release-manifest-schema/examples/gate-output.valid.json` | `packages/release-manifest-schema/fixtures/gate-output/expected.json` | Every V2-001 gate | CI evidence collector |
| Audit event | `infra/observability/repo-release-audit-event.schema.json` | `infra/observability/examples/repo-release-audit-event.valid.json` | `infra/observability/fixtures/audit-event/expected.json` | CI/release/waiver workflows | Audit log, dashboards |

Every gate must emit one JSON object conforming to `gate-output.schema.json` before exit. Required fields are `schema_version`, `gate_id`, `status_check_name`, `command`, `exit_code`, `result`, `started_at`, `finished_at`, `duration_ms`, `commit_sha`, `branch`, `ci_run_id`, `correlation_id`, `owner`, `artifacts[]`, `errors[]`, and `privacy_classification`.

Exit-code contract:

| Exit Code | Meaning | Branch Protection Result | Required Error Code Prefix |
|---|---|---|---|
| `0` | Passed with complete evidence | pass | none |
| `10` | Deterministic policy failure | fail | `V2-001-POLICY-` |
| `20` | Drift or generated output mismatch | fail | `V2-001-DRIFT-` |
| `30` | Missing required evidence or manifest field | fail | `V2-001-EVIDENCE-` |
| `40` | Tooling/runtime/configuration mismatch | fail | `V2-001-TOOLCHAIN-` |
| `50` | External provider unavailable | fail closed unless active emergency waiver exists | `V2-001-PROVIDER-` |
| `60` | Unauthorized actor, approver, or waiver | fail | `V2-001-AUTHZ-` |

Standard error messages must follow: `<prefix><stable_code> gate=<gate_id> owner=<owner> action="<human actionable fix>" evidence=<schema_or_fixture_path> correlation_id=<id>`. Messages must not include secrets, tokens, raw PII, full environment dumps, or app-store credentials.

## State Machines

### Release Candidate State

| State | Entry Criteria | Allowed Next States | Forbidden Actions |
|---|---|---|---|
| `candidate_created` | Commit SHA selected; release manifest draft created. | `ci_verified`, `failed` | Production deploy, staging deploy. |
| `ci_verified` | All required CI gates pass or approved unexpired waivers exist. | `preview_deployed`, `failed` | Artifact rebuild under same candidate ID. |
| `preview_deployed` | Preview uses exact manifest artifacts. | `staging_approved`, `failed`, `rollback_started` | Staging promotion without preview smoke. |
| `staging_approved` | Release owner and required domain owners approve. | `staging_deployed`, `failed` | Production promotion. |
| `staging_deployed` | Staging uses exact manifest artifacts. | `production_approved`, `failed`, `rollback_started` | Production promotion without staging smoke. |
| `production_approved` | Required approvals, smoke evidence, rollback pointer, and no expired waivers. | `production_deployed`, `failed` | Changing artifact IDs. |
| `production_deployed` | Production deployment completed. | `production_smoked`, `rollback_started` | Closing release before smoke. |
| `production_smoked` | Production smoke gates pass and alerts are clean. | `closed`, `rollback_started` | Mutating evidence except append-only notes. |
| `rollback_started` | Release manager starts rollback/forward-fix. | `rolled_back`, `forward_fixed`, `failed` | Deleting failed-release evidence. |
| `closed` | Evidence bundle complete. | terminal | Reusing candidate for another commit. |

### Migration Phase State

| State | Entry Criteria | Allowed Next States | Required Evidence |
|---|---|---|---|
| `expand_ready` | Additive DDL reviewed and preflight lock/row-count checks defined. | `expand_applied`, `failed` | Preflight SQL output and lock budget. |
| `expand_applied` | Additive DDL applied; old readers/writers still work. | `backfill_running`, `writers_enabled`, `failed` | Schema version and RLS verification. |
| `backfill_running` | Resumable backfill started with cursor metrics. | `backfill_complete`, `paused`, `failed` | Cursor, lag, batch metrics. |
| `backfill_complete` | Validation queries pass. | `writers_enabled`, `contract_ready` | Validation SQL output. |
| `writers_enabled` | Feature writes enabled behind flag or config. | `contract_ready`, `rollback_started`, `failed` | Smoke and error-rate evidence. |
| `contract_ready` | Old readers/writers retired in later release. | `contract_applied`, `rollback_started` | Client/version evidence. |
| `contract_applied` | Cleanup/destructive migration applied in separate release. | terminal | Cleanup validation. |

### Expo Update State

| State | Entry Criteria | Allowed Next States | Required Evidence |
|---|---|---|---|
| `update_candidate` | JS/assets update built for a specific app and runtime version. | `preview_channel`, `rejected` | Runtime version, source map, update group ID. |
| `preview_channel` | Update published to preview channel. | `staging_channel`, `reverted` | Device smoke on installed build. |
| `staging_channel` | Update published to staging channel. | `production_rollout`, `reverted` | Staging smoke and error check. |
| `production_rollout` | Update rollout started for production channel. | `complete`, `reverted`, `paused` | Rollout percent, app version, alert watch. |
| `complete` | Rollout reaches approved target and smoke passes. | terminal | Final manifest append. |
| `reverted` | Rollback or republish completes. | terminal | Revert evidence and device smoke. |

## Background Jobs and Async Work

| Workflow | Trigger | Required Command/Job | Blocks Merge | Blocks Promotion | Required Artifacts |
|---|---|---|---|---|---|
| Repo layout check | PR and release | `corepack pnpm repo:layout` | Yes | Yes | path ownership report |
| Dependency install | PR and release | `corepack pnpm install --frozen-lockfile` | Yes | Yes | lockfile verification |
| Lint/typecheck/unit | PR and release | `corepack pnpm repo:lint`, `repo:typecheck`, `repo:test:unit` | Yes | Yes | test reports |
| Integration suite | Affected service/app and release | `corepack pnpm repo:test:integration` | Yes when affected | Yes | service logs and reports |
| OpenAPI/generation | API source changes and release | `corepack pnpm api:lint`, `api:generate`, `api:check-drift`, `api:compat` | Yes | Yes | client manifest |
| Migration dry-run | DB migration changes and release | `corepack pnpm db:migration:check` | Yes when affected | Yes | migration manifest |
| Security scan | PR and release | `corepack pnpm repo:security` | Yes | Yes | secret/dependency/license/SBOM reports |
| Spec/docs drift | PR and release | `corepack pnpm repo:spec`, `repo:docs` | Yes | Yes | lint report |
| Expo config | Expo app changes and release | `corepack pnpm repo:expo` | Yes when affected | Yes for mobile release | app config/EAS report |
| Build | PR when affected and release | `corepack pnpm repo:build` | Yes when affected | Yes | build artifacts |
| Observability contract | Telemetry/dashboard/alert changes and release | `corepack pnpm repo:observability` | Yes when affected | Yes | telemetry schema, dashboard, and alert reports |
| Release dry-run | release candidate | `corepack pnpm repo:release-dry-run` | No for normal PR | Yes | release manifest and smoke plan |

## Affected-Change Detection Contract

Affected-change detection is advisory only. If the detector cannot prove the smaller gate set from committed config and package graph data, CI must run the full blocking gate set.

| Changed Path / Condition | Required Gates | Graph Rule | Full-Run Fallback |
|---|---|---|---|
| `services/core/go.mod`, `services/core/go.sum`, `.go-version`, `go.work`, `pnpm-workspace.yaml`, root `package.json`, `pnpm-lock.yaml`, `.node-version`, `.github/**`, `tools/**`, `scripts/**` | all merge gates except `repo:release-dry-run` unless release candidate | Treat as global owner change | Always full run |
| `apps/<app>/**` | `repo:layout`, `repo:format`, `repo:lint`, `repo:typecheck`, `repo:test:unit`, `repo:build`, app alias gate | Include dependent packages from `pnpm list --filter <app>... --json` | Full run if package graph fails |
| Expo app path `apps/customer-app/**`, `apps/picker-app/**`, `apps/rider-app/**` | app gates plus `repo:expo` | Include shared mobile packages and config references | Full run if runtime/channel mapping changes |
| `services/core/**` | `repo:service`, `repo:test:unit`, `repo:test:integration`, `repo:build`, `api:*` if Huma route/schema emission changes, `db:migration:check` if migrations change | Include Go module dependencies, emitted OpenAPI snapshots, generated TS clients, and affected UI/client consumers | Full run if service manifest, Go module, sqlc config, or OpenAPI emission metadata is missing |
| `frappe-apps/**` | Future native connector/POSNext gates only after a later accepted spec/ADR reopens the path; no current Phase 0 required gate | Future spec must define Python lock and migration graph | No current Phase 0 fallback |
| `packages/api-contracts/openapi/**` | `api:lint`, `api:generate`, `api:check-drift`, `api:compat`, app consumers and `services/core` emission checks | Generated client and compatibility snapshots are affected | Always include generated client drift |
| `packages/api-client-ts/**` | `api:check-drift`, `repo:typecheck`, consumers importing `@zapna/api-client-ts` | Reverse dependency graph | Full run if generated file edited by hand |
| `packages/design-tokens/**` | `tokens:check-drift`, `repo:ui`, affected app builds | Token output graph | Full run if token output graph missing |
| `packages/feature-flags-ts/**` | `flags:contract`, affected app builds | Reverse dependency graph | Full run if flag manifest missing |
| `infra/**` | `repo:infra`, `repo:security`, `repo:observability` where telemetry config changes | Infra validation graph | Full run for release-affecting config |
| `docs/**`, `specs/**` | `repo:spec`, `repo:docs`, `repo:security` for release/waiver policy files | Docs index graph | Full run if generated docs index changes without source; archived `specs_v2/**` paths are provenance/evidence-only and are not current workspace inputs |
| `packages/release-manifest-schema/**`, `docs/release/*.schema.json`, `infra/observability/**` | schema contract tests, `repo:release-dry-run`, `repo:observability` | All release evidence consumers affected | Always full release dry-run in non-production |

The detector source is `tools/affected-change-matrix/`. Required tests must include path-only changes, dependency-only changes, generated output changes, deleted package manifests, renamed packages, and detector provider failure. A detector timeout, parse error, missing package owner, missing lockfile entry, missing generated source mapping, or unknown file extension must set `affected_detection_result=full_run`.

## CI Gate Matrix (Authoritative Gate Inventory)

The gate names below are authoritative. Workspace Layout Contract entries such as `repo:toolchain`, `repo:go`, `repo:web`, `repo:service`, `repo:ui`, `repo:infra`, `repo:docs`, `repo:scripts`, `repo:tools`, `tokens:check-drift`, and `flags:contract` are alias or subcheck gates; they must appear in `ci-evidence.json` even when their branch-protection status rolls up under a broader status check. `repo:frappe` is paused future scope and is not a current Phase 0 gate.

| Gate ID | Status Check Name | Command | Alias / Subchecks | Merge Blocking Scope | Promotion Blocking Scope | Required Evidence |
|---|---|---|---|---|---|---|
| `repo:layout` | `repo-layout` | `corepack pnpm repo:layout --report json` | `repo:toolchain`, `repo:go`, `repo:web`, `repo:service`, `repo:ui`, `repo:infra`, `repo:scripts`, `repo:tools` | Always | Always | path ownership report, package manifest report, Go module report, CODEOWNERS report, toolchain/runner lock report |
| `repo:format` | `repo-format` | `corepack pnpm repo:format --check --report json` | Markdown, JSON, YAML, TS/TSX, Go/gofmt | Supported changed files | Release candidate | gate output JSON |
| `repo:lint` | `repo-lint` | `corepack pnpm repo:lint --report json` | direct transport lint, import policy, package coupling, Go vet/lint policy | Always | Always | lint report |
| `repo:typecheck` | `repo-typecheck` | `corepack pnpm repo:typecheck --report json` | JS/TS UI/client project checks | Affected JS/TS packages or full fallback | Always | typecheck report |
| `repo:test:unit` | `repo-test-unit` | `corepack pnpm repo:test:unit --report json` | Go unit suites and JS/TS package unit suites | Affected packages or full fallback | Always | test report with seed |
| `repo:test:integration` | `repo-test-integration` | `corepack pnpm repo:test:integration --report json` | Go core, DB, Redis, provider fake, service smoke | Affected service/app/integration config | Always | service logs and fixture report |
| `api:lint` | `api-lint` | `corepack pnpm api:lint --report json` | Huma-emitted OpenAPI 3.1 plus Redocly rules | API source affected | Always | OpenAPI lint report |
| `api:generate` | `api-check-drift` | `corepack pnpm api:generate --report json` | Huma OpenAPI emission and TypeScript generator execution | API source affected | Always | generation report and manifest |
| `api:check-drift` | `api-check-drift` | `corepack pnpm api:check-drift --report json` | generated TS, query hooks, snapshots | API/generated/client consumers affected | Always | generated diff report |
| `api:compat` | `api-compat` | `corepack pnpm api:compat --report json` | compatibility snapshot, V2-050 link | API source affected | Always | compatibility report |
| `tokens:check-drift` | `repo-build` | `corepack pnpm tokens:check-drift --report json` | design-token outputs | Token source/output affected | Always when UI release | token diff report |
| `flags:contract` | `repo-build` | `corepack pnpm flags:contract --report json` | feature flag client contract | Feature flag package affected | Always | flag contract report |
| `db:migration:check` | `db-migration-check` | `corepack pnpm db:migration:check --report json` | migration manifest, RLS, lock budget | Migration affected | Always | migration manifest and preflight output |
| `repo:security` | `repo-security` | `corepack pnpm repo:security --report json` | gitleaks, OSV, pnpm audit, licensee, syft, grype, CODEOWNERS | Always | Always | scan reports, SBOM, suppression report |
| `repo:spec` | `repo-spec` | `corepack pnpm repo:spec --report json` | stale terms, scaffold filler, blocked-decision lint, allowlist validation | Specs/docs affected | Always | spec lint report |
| `repo:docs` | `repo-docs` | `corepack pnpm repo:docs --report json` | docs index and generated docs | Docs affected | Always | docs drift report |
| `repo:expo` | `repo-expo` | `corepack pnpm repo:expo --report json` | SDK/New Architecture policy, Expo dependency install policy, Expo Doctor/dependency validation, EAS profiles, development/preview native-module evidence, runtime/channel, source maps, public config, legacy mobile dependency blocks | Expo app/config affected | Mobile release only | Expo config report |
| `repo:build` | `repo-build` | `corepack pnpm repo:build --report json` | Go core backend, apps, JS/TS packages, Expo prebuild/config | Buildable package affected | Always | build artifact report |
| `repo:observability` | `repo-observability` | `corepack pnpm repo:observability --report json` | metrics, audit schema, dashboards, alerts | Telemetry config affected | Always | telemetry schema and alert report |
| `repo:release-dry-run` | `repo-release-dry-run` | `corepack pnpm repo:release-dry-run --report json` | manifest, artifact list, rollback pointer, smoke plan, waiver check | Not required for ordinary PR | Always before staging/production | release manifest, CI evidence, smoke plan |

## Permissions Matrix

| Action | Engineer | Package Owner | Release Manager | SRE | Security Owner | Mobile Release Owner | CI Bot |
|---|---|---|---|---|---|---|---|
| Create PR | Allowed | Allowed | Allowed | Allowed | Allowed | Allowed | Denied |
| Approve owned code | Denied for own PR | Allowed by CODEOWNERS | Allowed for release files | Allowed for infra/release files | Allowed for security files | Allowed for Expo/mobile files | Denied |
| Modify protected branch directly | Denied | Denied | Denied | Denied | Denied | Denied | Denied except merge automation |
| Change branch protection | Denied | Denied | Denied | Allowed with Security co-approval | Allowed with SRE co-approval | Denied | Denied |
| Add runtime dependency | PR only | Approves package use | Denied unless owner | Denied unless infra | Reviews risk/license | Reviews mobile SDK risk | Enforces policy |
| Add/rotate secret reference | PR only, no secret value | Reviews package need | Reviews release impact | Approves env wiring | Approves secret policy | Approves EAS/mobile env | Validates no value in source |
| Create release candidate | Denied | Denied | Allowed | Allowed | Denied | Allowed for mobile artifacts | Produces manifest |
| Promote to production | Denied | Denied | Allowed after gates | Co-approves infra/data | Co-approves security-sensitive changes | Co-approves mobile release | Executes approved workflow |
| Approve waiver | Denied | Denied | Allowed for release gates | Allowed for infra/data gates | Required for security gates | Required for mobile gates | Enforces expiry |
| Roll back release | Denied | Denied | Allowed | Allowed for infra/backend | Advises security incident rollback | Allowed for mobile update/channel rollback | Executes approved workflow |
| Change baseline toolchain pin | PR only | Reviews affected package | Reviews release impact | Required approval | Required for scanner/security pins | Required for Expo/EAS pins | Validates matrix and lockfiles |
| Apply branch-protection ruleset | Denied | Denied | Reviews release impact | Required approval and executor | Required co-approval | Denied unless mobile gate affected | Applies approved ruleset only |
| Provision artifact storage | Denied | Denied | Approves release use | Required owner | Reviews retention/security policy | Reviews mobile artifact references | Verifies access and Object Lock |
| Modify observability alert route | PR only | Reviews owned package alerts | Required for release alerts | Required approval | Required for security alerts | Required for mobile alerts | Validates route/runbook schema |
| Use emergency release path | Denied | Denied | Required approval | Required approval | Required approval | Required if mobile affected | Executes only with unexpired waiver |

## Security and Privacy

- Secret values must never be committed in source, generated files, logs, snapshots, mobile app config public fields, EAS public variables, crash reports, or release manifests.
- Environment manifests must distinguish public runtime config from secrets. Variables safe for public client bundling must be explicitly prefixed and reviewed.
- EAS environment variables must be scoped by environment and visibility; production mobile builds must not depend on local developer environment variables.
- CI must scan full history of changed files for provider credentials, private keys, app-store credentials, payment keys, EAS tokens, JWT keys, production database URLs, and PII fixtures.
- CODEOWNERS must cover `.github/`, `infra/`, `scripts/`, `tools/`, `services/core/`, `packages/api-contracts/`, `packages/api-client-ts/`, `packages/release-manifest-schema/`, Expo app configs, and service deployment config.
- Dependency policy must block unapproved licenses, abandoned packages for runtime use, direct commerce platform dependencies that displace owned domain logic, and packages that collect telemetry without review.
- Release manifests must store hashes and artifact IDs, not secrets.
- CI logs must redact known token patterns and must not print full environment maps.
- Any gate waiver must be auditable, expiring, and linked to a tracked issue.
- CI and release artifacts must carry one privacy class: `public_build_metadata`, `internal_operational`, `confidential_security`, or `restricted_secret_response`. `restricted_secret_response` artifacts are never promoted, retained only in the security incident system, and referenced by incident ID only.
- Log and artifact scrubber rules live in `security/artifact-scrubbers.yml` and must redact tokens, authorization headers, app-store credentials, database URLs, private keys, customer identifiers, merchant identifiers, device identifiers, geolocation, and raw production data fixtures before upload.
- Privacy fixtures in `security/fixtures/pii-scrubbing/` must include fake customer, merchant, location, token, and credential patterns. `repo:security` fails if any fixture value appears in uploaded reports or manifest examples.
- Retention and deletion control owner is Security for security findings and Platform/SRE for release evidence. V2-001 artifacts are retained for 180 days minimum unless V2-052 assigns a longer class; early deletion requires Security, SRE, and Release owner approval plus `release.evidence_deleted` audit event.
- Spec lint allowlist entries are stored only in `docs/release/spec-lint-allowlist.json`. Matching supports `literal` and `glob` only, never arbitrary regex. Expiry timestamps are UTC ISO-8601, reviewers must include Platform and Security, and each entry must be `evidence_only=true`.

## Security Scanner and Suppression Contract

| Scanner | Blocking Threshold | Suppression Path | Escalation Owner | Runbook |
|---|---|---|---|---|
| `gitleaks@8.27.2` | Any high-confidence secret or credential pattern | `security/suppressions/gitleaks.json` | Security owner | `docs/runbooks/security/secret-rotation.md` |
| `osv-scanner@2.0.2` | Any critical vulnerability in runtime or build artifact dependency; high vulnerability blocks production promotion unless waived | `security/suppressions/osv.json` | Security owner | `docs/runbooks/security/dependency-vulnerability.md` |
| `pnpm audit` | Critical runtime vulnerability or malware advisory | `security/suppressions/pnpm-audit.json` | Security owner | `docs/runbooks/security/dependency-vulnerability.md` |
| `licensee@9.18.0` | License outside `security/license-policy.json` allowlist for runtime/build dependency | `security/suppressions/license.json` | Security owner and Legal/Compliance approver if present | `docs/runbooks/security/license-exception.md` |
| `syft@1.25.0` | SBOM missing for a release artifact | no suppression for release promotion | Platform/SRE | `docs/runbooks/release/sbom-generation.md` |
| `grype@0.92.0` | Critical image vulnerability or high vulnerability with known exploit in production artifact | `security/suppressions/grype.json` | Security owner | `docs/runbooks/security/image-vulnerability.md` |

Suppressions must include scanner, finding ID, artifact/package, owner, reason, compensating control, expiry in UTC, issue link, and approver. Expired suppressions fail `repo:security`. Secret findings cannot be suppressed after merge; the required path is removal, rotation assessment, and incident decision.

## Emergency Waiver/Release Operations

Emergency waivers are for release-system failures, not for bypassing known product defects. Allowed reasons are CI provider outage, artifact provider read outage with intact previous production rollback pointer, confirmed false-positive scanner finding with Security approval, or urgent rollback of a defective production release.

| Requirement | Contract |
|---|---|
| Runbook | `docs/runbooks/release/emergency-waiver.md` |
| Ledger | `docs/release/waivers/<yyyyMMddTHHmmssZ>-<gate_id>.json` |
| Required approvers | Release owner, SRE, Security owner; Mobile release owner if `repo:expo` or store evidence is affected; Data owner if `db:migration:check` is affected |
| Maximum duration | 24 hours for merge-blocking gate waiver; 4 hours for production emergency release path; no auto-renewal |
| Compensating controls | Manual command transcript, artifact hash verification, rollback pointer verification, alert watch owner, and issue link |
| Audit events | `waiver.created`, `waiver.revoked`, `waiver.expired`, `release.emergency_path_used`, `branch_protection.changed` if branch rules change |
| Monitoring | PagerDuty service `release-engineering` and Slack channel `#release-eng-alerts` until waiver closed |
| Post-event review | Required within 2 business days with root cause, gates affected, customer or operational impact, follow-up owner, and due date |
| Rollback verification | Previous release manifest must be readable, artifact digests or S3 version IDs must verify, and rollback smoke command must have a recorded owner before emergency promotion |

CI provider outage does not permit direct push to protected branches. If GitHub Actions cannot run, the emergency path records locally executed command outputs, signatures, and hashes, then requires a follow-up PR that imports the evidence and re-runs normal CI after provider recovery.

## Failure Modes

| Failure | Required Behavior | Recovery | Required Test/Gate |
|---|---|---|---|
| Generated client drift | CI fails; PR cannot merge. | Run generator, review generated diff, commit source and output together. | `api:check-drift` |
| OpenAPI breaking change without version plan | CI fails. | Add V2-050-compatible version/deprecation plan or make additive change. | `api:compat` |
| Stale mobile term introduced | CI fails unless allowlisted with expiry and reason. | Rewrite to Expo/React Native/TypeScript terms or add approved evidence-only allowlist. | `repo:spec` |
| Repeated scaffold filler introduced | CI fails for implementation specs. | Replace filler sections with feature-specific contract. | `repo:spec` |
| Secret committed in PR | CI fails and release promotion is blocked. | Rotate exposed secret if necessary, remove from source, document incident decision. | `repo:security` |
| EAS update targets wrong runtime | Mobile release is blocked. | Publish to compatible channel/runtime or build new binary. | `repo:expo` |
| Artifact rebuilt between staging and production | Promotion is blocked because artifact IDs differ. | Start a new release candidate with new manifest. | `repo:release-dry-run` |
| Migration lacks rollback or forward-fix plan | Merge and promotion are blocked. | Add migration manifest with phase, validation, and recovery. | `db:migration:check` |
| CI provider outage | Protected branches remain blocked except approved emergency waiver. | Use documented emergency release path with release owner, SRE, and security approval. | Waiver ledger check |
| Expired waiver remains active | Promotion fails. | Renew with new approval or remove waiver by fixing gate. | `repo:release-dry-run` |
| Production smoke fails | Release remains open; rollback or forward-fix starts. | Follow release candidate state machine. | Production smoke evidence |
| Branch ruleset drifts from source of truth | `github:rulesets:verify` fails; protected branch changes cannot be considered compliant. | Reapply `.github/rulesets/v2-001-branch-protection.json` or revert the source PR. | `repo:layout`, branch-protection config test |
| Artifact object is missing or overwritten | Promotion fails closed. | Use previous closed release manifest for rollback or create a new candidate; never rebuild under same candidate. | artifact immutability/restore test |
| Affected-change detector errors or returns unknown file | CI runs full gate set. | Fix detector config after full-run evidence is recorded. | affected-change matrix test |
| Telemetry backend or alert route missing | Promotion fails because support cannot observe release baseline. | Restore dashboard/alert IaC and re-run `repo:observability`. | observability contract test |

## Edge Cases

- Package affected detection misses a generated file change; full release dry-run must still run global generation drift checks.
- Multiple Expo apps share packages but have different runtime-version policies; manifest must record app-specific runtime versions.
- API contract changes are additive but generated client changes alter app bundle size or tree-shaking behavior; app build gate must still pass.
- A dependency is dev-only locally but bundled into mobile production output; dependency policy must classify actual bundle impact.
- A feature spec adds a migration and a generated client in one PR; both `db:migration:check` and `api:check-drift` must pass before merge.
- A release contains no code changes but changes environment manifests; release dry-run and secret/public-config checks still run.
- Emergency production config rollback does not change git SHA; release evidence must still append the config artifact ID and rollback reason.

## UI/UX Requirements

V2-001 owns no product UI. It requires UI-producing specs to inherit these repository gates:

- Every web or Expo app must have loading, empty, error, denied, offline/stale, and success state test hooks once the owning app spec defines screens.
- UI packages must consume generated design tokens and shared UI packages from the workspace.
- App code must use generated clients or approved repositories, not ad hoc transport in screen components.
- Visual regression gates are required only when the owning UI spec introduces screens or reusable visual components.

## Observability Contract

Telemetry source of truth is `infra/observability/repo-release-telemetry.schema.json`, `infra/observability/repo-release-dashboard.grafana.json`, and `infra/observability/alerts/repo-release-alerts.yml`. Metrics are emitted through OpenTelemetry Collector `0.126.0` into the Prometheus-compatible `platform-observability` backend. Dashboards are managed as Grafana JSON IaC under `infra/observability/`; manual dashboard edits are non-authoritative and must be overwritten by IaC.

| Signal | Metric/Event | Producer | Consumer | Schema / Payload | Owner | Privacy Class | Alert / Route |
|---|---|---|---|---|---|---|---|
| CI gate duration | `repo_ci_gate_duration_seconds` | GitHub Actions evidence collector | Prometheus, CI health dashboard | labels: `gate_id`, `status_check_name`, `branch`, `result`, `package`, `ci_run_id` | Platform | `internal_operational` | p95 fast-path > 15m for 3 business days -> PagerDuty `release-engineering` |
| CI gate failures | `repo_ci_gate_failures_total` and `repo.ci_gate_failed` | Gate wrapper | Prometheus, audit log, support dashboard | audit schema with stable failure code and owner/action | Platform | `internal_operational` | Any required protected-branch gate failing on `main` > 30m -> `#release-eng-alerts` |
| Release promotions | `release_artifact_promotions_total` and `release.artifact_promoted` | Release workflow | Release dashboard, audit log | release candidate ID, env_from, env_to, artifact hashes, approval IDs | Release owner | `internal_operational` | Failed production promotion -> PagerDuty |
| Release rollback | `release_rollback_started_total`, `release.rollback_started`, `release.rollback_completed` | Release workflow | Release dashboard, audit log, V2-023 evidence | release candidate ID, reason code, rollback pointer, verification result | Release owner | `internal_operational` | Any production rollback -> PagerDuty |
| Generated drift | `repo_generated_drift_detected_total`, `repo.generated_drift_detected` | `api:check-drift`, `tokens:check-drift` | CI dashboard, audit log | artifact type, source hash, generated hash, package | Backend/Platform | `internal_operational` | Any drift on protected branch -> `#release-eng-alerts` |
| Secret scan hit | `repo_secret_scan_findings_total`, `repo.secret_scan_blocked` | `repo:security` | Security dashboard, audit log | scanner, severity, file hash, finding type, no secret value | Security owner | `confidential_security` | Any high-confidence secret -> PagerDuty `security` and release block |
| Dependency block | `repo_dependency_policy_blocks_total` | `repo:security` | Security dashboard | package, version, reason, advisory ID | Security owner | `internal_operational` | Any production runtime block -> `#security-alerts` |
| Expo release block | `repo_expo_release_blocks_total` | `repo:expo` | Mobile release dashboard | app, profile, runtime version, channel, reason | Mobile release owner | `internal_operational` | Any production profile block -> `#mobile-release` |
| Migration block | `repo_migration_gate_blocks_total`, `migration.gate_blocked` | `db:migration:check` | Release dashboard, data support dashboard | service, migration ID, phase, reason, rollback/forward-fix state | Data/SRE | `internal_operational` | Any production migration block -> PagerDuty |
| Waiver lifecycle | `waiver.created`, `waiver.revoked`, `waiver.expired` | waiver workflow | Audit log, release dashboard | waiver ID, gate, approvers, expiry, issue link, no secrets | Release/Security | `internal_operational` | Waiver expiring within 2h during active release -> `#release-eng-alerts` |
| Branch protection changes | `branch_protection.changed` | ruleset apply workflow | Audit log, security dashboard | previous ruleset hash, new ruleset hash, actor, approvers, reason | SRE/Security | `internal_operational` | Any out-of-band drift -> PagerDuty |

Audit events must use `infra/observability/repo-release-audit-event.schema.json`. Required fields are `schema_version`, `event_name`, `event_id`, `idempotency_key`, `correlation_id`, `producer`, `actor_type`, `actor_id_hash`, `resource_type`, `resource_id`, `commit_sha`, `ci_run_id`, `release_candidate_id`, `result`, `reason_code`, `privacy_class`, and `created_at`. Producers provide at-least-once delivery; consumers must deduplicate by `idempotency_key`. Event payloads must not contain raw secrets, full environment maps, customer PII, merchant PII, or app-store credentials.

Required dashboards:

- `infra/observability/repo-release-dashboard.grafana.json`: CI health by gate, duration, failure reason, package, and protected branch.
- `infra/observability/release-candidates-dashboard.grafana.json`: release candidates by state, environment, artifact digest, approval status, rollback pointer, and waiver age.
- `infra/observability/generated-artifacts-dashboard.grafana.json`: generated artifact drift by package and generator version.
- `infra/observability/security-findings-dashboard.grafana.json`: secret/dependency/license findings by severity, owner, age, and expiry.
- `infra/observability/mobile-release-dashboard.grafana.json`: Expo builds/updates by app, profile, runtime version, channel, status, and rollback method.
- `infra/observability/migration-gates-dashboard.grafana.json`: migration gate status by service, release candidate, phase, and rollback/forward-fix state.

Alert rules live in `infra/observability/alerts/repo-release-alerts.yml`. Every alert must include severity, owner, PagerDuty or Slack route, runbook URL, dashboard URL, and suppression policy. Missing route or runbook fails `repo:observability`.

## Testing Plan

Unit tests:

- Release manifest schema validation.
- Gate output schema validation for every exit-code class and standard error prefix.
- Toolchain matrix validation against `.go-version`, `services/core/go.mod`, `.node-version`, root `package.json`, lockfiles, runner image lock, and scanner config files.
- Waiver expiry and gate applicability.
- Dependency policy classification.
- Mobile dependency hardening for `expo-background-fetch`, `expo-barcode-scanner`, `sentry-expo`, `react-native-fs`, `newArchEnabled: false`, unapproved AsyncStorage imports, legacy `expo-file-system` calls outside the approved adapter, and unwaived new `expo-av` media work.
- Expo SDK baseline validation that rejects SDK 53 active pins and requires Expo SDK 56-or-later release-owner-approved stable train metadata.
- Spec lint allowlist literal/glob matching, UTC expiry, reviewer requirements, and `evidence_only=true`.
- Stale-term and repeated-scaffold spec lint rules.
- Huma-emitted OpenAPI source hash to generated client manifest hash calculation.
- Affected-change matrix mapping for path changes, package graph changes, generated output changes, unknown extensions, and detector failure fallback.
- Metrics and audit-event schema validation, including idempotency key and privacy-class requirements.

Integration tests:

- CI workflow dry-run over a fixture workspace containing Go core backend, web, Expo, package, docs, and migration changes.
- Local-vs-CI toolchain determinism fixture that runs Huma OpenAPI emission and TypeScript client generation in the pinned runner image and on a local pinned toolchain, then compares generated OpenAPI client and manifest hashes.
- Generated client drift check with changed Huma/OpenAPI source and stale generated output.
- Secret scan fixture with fake tokens that match detector patterns.
- Migration manifest check with missing rollback/forward-fix fields.
- Expo config validation against fixture app profiles and environment mappings.
- Expo Doctor/dependency validation fixture for changed mobile dependencies, including evidence that Expo SDK modules were added through `npx expo install` or the workspace-controlled Expo install command.
- EAS development and preview build evidence fixture for a native-module change, with a negative fixture proving Expo Go-only evidence cannot satisfy release readiness.
- Branch-protection config test that reads `.github/rulesets/v2-001-branch-protection.json`, verifies protected branch names, exact status-check names, required reviews, bypass restrictions, and rollback PR path.
- Artifact storage integration test that writes a fixture object to the Object Lock bucket path, proves overwrite is rejected, records version ID, and retrieves the artifact for rollback verification.
- Observability integration test that validates dashboard JSON, alert routes, runbook links, and sample metric/audit payload ingestion.
- Emergency waiver simulation for CI provider outage, including approver validation, expiry, audit event, rollback pointer verification, and post-event review template validation.

Contract tests:

- Release manifest JSON schema.
- CI evidence JSON schema.
- API client manifest JSON schema.
- Mobile release manifest JSON schema.
- Migration manifest JSON schema.
- Dependency policy JSON schema.
- Waiver ledger JSON schema.
- Spec lint allowlist JSON schema.
- Gate output JSON schema.
- Repo release audit-event JSON schema.
- Observability dashboard and alert IaC schema.

E2E/release tests:

- Create release candidate from a fixture commit, run release dry-run, promote to preview/staging in a non-production environment, and verify artifact IDs remain stable.
- Simulate failed production smoke and verify state moves to `rollback_started` with evidence retained.
- Simulate EAS update runtime mismatch and verify production release is blocked.
- Simulate missing release artifact and verify production promotion fails closed, then restore the previous closed release artifact from recorded digest or S3 version ID.
- Simulate branch-protection ruleset rollback by reverting a bad ruleset PR and verifying required status checks match the previous approved hash.
- Simulate emergency rollback during CI provider outage and verify normal CI must re-run and attach evidence after provider recovery.

Permission tests:

- CODEOWNERS-required files reject PR approval by non-owner in branch-protection test mode.
- Waiver approval by unauthorized actor is rejected.
- Branch protection change requires SRE and Security approval evidence.
- Emergency waiver rejects missing Release owner, SRE, Security owner, Mobile owner for mobile gates, or Data owner for migration gates.

Concurrency tests:

- Two release candidates for the same commit cannot both be promoted to production unless one is closed or cancelled.
- A waiver expiring during promotion blocks promotion at final gate.
- Generated client source changes during release dry-run create a new candidate instead of mutating the existing manifest.

## Acceptance Criteria

- [ ] `services/core` is a Go 1.26.x module, the JS/TS workspace is pnpm-based, package manager and Node version are pinned for UI/client tooling, and all active JS/TS packages are included in workspace discovery.
- [ ] Versioned Toolchain and Runner Matrix is implemented exactly in repo config files, Go module files, lockfiles, scanner configs, and runner-image lock, including lockfile-resolved Expo SDK train evidence; `repo:toolchain` or `repo:layout` fails if any listed version, owner, SDK train, approval, or config path is missing.
- [ ] Required top-level directories and baseline package/app/service manifests exist or the layout gate fails with a clear owner/action.
- [ ] JS/TS package names and package manifests follow the Package and App Baseline, including required fields and Next.js web baseline unless an approved numbered amendment exists.
- [ ] Expo customer, picker, and rider app packages use app-local Expo config, EAS profiles, TypeScript config, route root, pnpm package scripts, and the approved Expo SDK 56-or-later stable train with React Native New Architecture enabled and not disabled anywhere.
- [ ] No obsolete mobile workspace manager or obsolete mobile framework package path is required by the repo baseline.
- [ ] Huma v2 emits OpenAPI 3.1 from `services/core`, contract snapshots live under `packages/api-contracts`, generated TypeScript client output lives under `packages/api-client-ts`, and CI fails on drift.
- [ ] OpenAPI client generation uses the pinned generator/config, records generator/query-hook framework versions, writes compatibility snapshots, and blocks breaking changes without V2-050 evidence.
- [ ] Web and Expo app code cannot merge direct screen/component transport calls outside approved generated-client adapters.
- [ ] CI blocks missing CODEOWNERS coverage for required paths.
- [ ] CI blocks unclassified dependencies, blocked licenses, high-confidence secrets, unsafe public runtime config, and unapproved mobile legacy dependencies/patterns including `expo-background-fetch`, `expo-barcode-scanner`, `sentry-expo`, `react-native-fs`, `newArchEnabled: false`, unapproved AsyncStorage use, legacy `expo-file-system` APIs outside the approved adapter, and unwaived new `expo-av` media work.
- [ ] Security scanners use the named versions, thresholds, suppression schemas, escalation owners, and runbooks; expired suppressions or unsuppressed blocking findings fail `repo:security`.
- [ ] CI blocks stale mobile terms and repeated V2 scaffold filler in implementation specs unless explicitly allowlisted in `docs/release/spec-lint-allowlist.json` with literal/glob matcher, owner, Platform and Security reviewers, reason, UTC expiry, target file, and evidence-only scope.
- [ ] Release dry-run produces release, CI evidence, API client, SBOM, and, where applicable, migration and mobile manifests.
- [ ] All manifest, ledger, gate-output, telemetry, and audit-event schemas have valid examples and fixture expected outputs, and every gate emits the standard JSON output before exit.
- [ ] Branch protection for `main` and `release/*` is applied from `.github/rulesets/v2-001-branch-protection.json`, requires the exact status-check names in this spec, rejects out-of-band drift, and has a tested rollback PR path.
- [ ] Affected-change detection follows the deterministic path/package/generated-artifact matrix and defaults to full run on timeout, parse error, unknown file type, missing owner, missing lockfile mapping, or generated dependency ambiguity.
- [ ] Artifact storage is provisioned before release dry-run: GHCR digests and AWS S3 Object Lock paths reject overwrite, retain objects for at least 180 days, expose version IDs/hashes, and can restore the previous closed release for rollback.
- [ ] Preview, staging, and production promotion use the same artifact identifiers.
- [ ] Migration gate enforces expand/backfill/contract phases, RLS verification, resumable backfills, and rollback or forward-fix instructions.
- [ ] Expo gate enforces `development`, `preview`, and `production` profiles, environment binding, runtime-version policy, update-channel mapping, submit profiles, source-map policy, no public secrets, Expo Doctor/dependency validation before internal distribution, Expo SDK module installation through `npx expo install` or the workspace-controlled Expo install command, and EAS `development` plus `preview` build evidence for native-module validation. Expo Go-only output is rejected as release-readiness evidence.
- [ ] Production store submission remains blocked unless BD-001 is resolved; non-store Expo build/profile validation may proceed.
- [ ] Production smoke evidence is attached to release manifest before release closure.
- [ ] Rollback flow is rehearsed in staging for Go core/web artifact rollback, migration forward-fix, and EAS update rollback.
- [ ] Emergency waiver/release operations use the named runbook, approvers, maximum duration, audit events, monitoring route, rollback verification, and post-event review; unauthorized, expired, or incomplete waivers fail release dry-run.
- [ ] Observability implementation sends metrics and audit events to the named observability backend, validates dashboard/alert IaC, includes owner/runbook/route on every alert, and redacts disallowed data from telemetry payloads.
- [ ] CI/release artifacts are privacy-classified, scrubbed with `security/artifact-scrubbers.yml`, tested with fake PII/credential fixtures, and retained/deleted only through the owner-approved process.

## Rollout Plan

1. Add machine-readable schemas, examples, and fixtures for release manifest, CI evidence, API client manifest, mobile release manifest, migration manifest, dependency policy, waiver ledger, allowlist, gate output, telemetry, and audit events.
2. Provision authoritative artifact storage before release dry-run: GHCR repositories, AWS S3 Object Lock bucket `zapna-release-artifacts`, retention policy, Object Lock compliance settings, cosign key policy, and restore verification fixture.
3. Add Go toolchain pins, JS/TS toolchain pins, runner image lock, scanner configs, package/app/service baseline checks, affected-change detector, and gate wrappers in report-only mode.
4. Report-only triage exit criteria: one complete CI run on `main`, one fixture PR touching each path family in Affected-Change Detection Contract, zero P0/P1 false positives, all P0/P1 real violations assigned to named owners, issue links for all remaining lower-severity violations, and Platform/SRE/Security/Release sign-off.
5. Fix existing violations or add expiring evidence-only allowlist entries owned by Platform/SRE and reviewed by Security. All allowlist entries must use UTC expiry and literal/glob matching.
6. Apply `.github/rulesets/v2-001-branch-protection.json` to `main` and `release/*` in report-only verification, then turn on merge-blocking status checks after sign-off. Cutover owner is SRE; rollback owner is SRE with Security co-approval.
7. Branch-protection rollback plan: revert the ruleset/workflow PR or apply an emergency waiver with previous ruleset hash, reason, expiry, and `branch_protection.changed` audit event. Manual UI weakening without a source PR is non-compliant and must be reverted.
8. Add release dry-run workflow and require it for staging and production promotion. Release dry-run must fail until artifact storage, observability dashboards, alert routes, and rollback pointer verification pass.
9. Add artifact promotion workflow that reuses immutable artifact IDs, S3 object version IDs, EAS IDs, and manifest hashes from the release manifest. Rebuild between environments creates a new release candidate.
10. Add emergency waiver workflow and run the CI provider outage simulation, false-positive scanner simulation, and urgent rollback simulation. Post-event review template must be validated before any emergency path can be used for production.
11. Run staging rehearsal: generated client drift failure, secret scan failure, dependency/license block, branch-protection drift, affected-detector full-run fallback, missing artifact restore, migration block, EAS runtime mismatch, observability alert route, production-smoke failure, and rollback state transition.
12. Mark V2-001 implemented only after the exact branch-protection checks are active, Object Lock restore has passed, telemetry dashboards are live from IaC, emergency waiver tests pass, and V2-023 can consume release evidence without manual reconstruction.

## Implementation Notes

- Do not copy low-signal resource CRUD/state-machine content from the scaffolded V2-001 file.
- Treat old specs and old ADR mentions as evidence only.
- Keep V2-001 focused on repo and release foundations; domain APIs, product states, and user journeys belong to downstream specs.
- Prefer machine-readable manifests and CI checks over prose-only release promises.
- Use allowlists sparingly; every allowlist entry must expire.
- Store release artifacts only in the authoritative GHCR digest or AWS S3 Object Lock paths defined in this spec. Source files may contain schemas and generated code, not production secrets.
- Do not mark downstream production launch ready from V2-001 evidence alone; this spec proves release infrastructure, not product behavior.

## BLOCKED DECISIONS

### BD-001 - App-Store Account Ownership and Production Store Submission

- Owner: Mobile release owner, with Release owner approval and any required legal/commercial account owner.
- Required decision: Confirm Apple App Store and Google Play account ownership, credentials custody, tester/program requirements, allowed submit profiles, and whether new Google Play testing requirements apply to customer, picker, and rider apps.
- Engineering gate: V2-001 may implement Expo config validation, EAS build profile checks, runtime-version policy, update-channel mapping, and non-store release evidence before this decision. Production store submission, production mobile rollout, and downstream launch approval in V2-010, V2-015, V2-016, and V2-023 remain blocked until BD-001 is resolved and the resulting account/submission constraints are committed to the relevant mobile release specs and runbooks.

### Non-Blocking External Decision - Regional DR

- Owner: V2-054.
- Required decision: Multi-region DR targets.
- Engineering gate: Not a V2-001 blocker. V2-001 covers ordinary release rollback only and must not claim regional DR readiness.

## Definition of Done

- Workspace layout, `services/core` Go module/toolchain policy, scripts, CODEOWNERS, dependency policy, generated-client policy, Expo/EAS policy, and release-manifest schemas are implemented.
- Protected branch settings for `main` and `release/*` require the exact blocking gates from CI Gate Matrix and verify against `.github/rulesets/v2-001-branch-protection.json`.
- Versioned Toolchain and Runner Matrix is implemented in repo config, Go module files, lockfiles, runner image lock, and scanner configs, with deterministic local-vs-CI generation evidence.
- Huma-emitted OpenAPI snapshots, generated clients, design-token outputs, release manifests, migration manifests, and mobile manifests have drift checks where applicable.
- Release dry-run produces schema-valid evidence that V2-023 can consume without manual reconstruction, including artifact hashes, S3 version IDs, GHCR digests, waiver state, telemetry links, and rollback pointer.
- Artifact storage immutability, retention, and restore tests pass for GHCR and AWS S3 Object Lock paths.
- Affected-change detection tests prove required gates cannot be skipped and default to full run on ambiguity or detector failure.
- Emergency waiver, CI outage, branch-protection rollback, and post-event review simulations pass.
- Observability dashboards, alert routes, audit-event schemas, and metric payload schemas are applied from IaC and tested.
- Staging rehearsal proves at least one blocked generated-client drift, one blocked secret, one dependency/license block, one branch-protection drift, one affected-detector full-run fallback, one blocked migration, one blocked EAS runtime mismatch, one failed smoke rollback, one missing artifact restore, and one successful promotion path.
- Findings from V2-001 validation are resolved or documented with expiring allowlist entries.
- BD-001 is resolved before any production store submission or production mobile rollout is claimed.
