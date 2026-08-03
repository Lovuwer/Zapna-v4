# V2-001 Workspace Toolchain Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Establish the first Zapna repo scaffold with pinned toolchains, pnpm workspace discovery, required ownership paths, baseline manifests, and report-producing layout/toolchain gates.
**Architecture:** Root repo config controls JS/TS workspace discovery, while `services/core` remains a Go module outside pnpm workspace discovery. Baseline gates live behind root scripts and emit JSON evidence before later CI wiring.
**Tech Stack:** Go 1.26.x, Node.js 22.16.0, pnpm 10.12.1 through Corepack, TypeScript 5.8.3, GitHub Actions runner lock files, JSON schema fixtures.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming any task, checklist item, command, or plan is complete.
- [ ] Record fresh verification evidence for every command in this plan: command, exit code, pass/fail summary, and artifact path when one is produced.
- [ ] If any required command cannot run, mark this slice `blocked` with the exact missing tool, config, credential, or dependency.
- [ ] After this slice is verified by its implementation agent, hand it to the independent production-readiness review in `docs/plans/V2-001-05-production-readiness-review.md`.
- [ ] The implementation agent cannot self-approve production readiness.

## Owned Files And Directories

- `.go-version`
- `.node-version`
- `package.json`
- `pnpm-workspace.yaml`
- `pnpm-lock.yaml`
- `tsconfig.base.json`
- `CODEOWNERS`
- `.github/ci/runner-images.lock.json`
- `.github/ci/services.lock.json`
- `apps/customer-app/`
- `apps/picker-app/`
- `apps/rider-app/`
- `apps/operator-dashboard/`
- `apps/admin-dashboard/`
- `apps/onboarding-wizard/`
- `apps/owner-portal/`
- `apps/customer-web/`
- `services/core/service.manifest.json`
- `packages/design-tokens/`
- `packages/ui-rn/`
- `packages/ui-web/`
- `packages/feature-flags-ts/`
- `packages/eslint-config-zapna/`
- `packages/tsconfig/`
- `packages/test-utils/`
- `packages/release-manifest-schema/`
- `infra/`
- `scripts/`
- `tools/repo-layout/`
- `tools/repo-toolchain/`
- `security/`

## Tasks

- [ ] Create root toolchain pins.
  - Write `.node-version` with `22.16.0`.
  - Write `.go-version` with the selected Go `1.26.x` patch once confirmed.
  - Write root `package.json` with `private: true`, `packageManager: "pnpm@10.12.1"`, `engines.node: "22.16.0"`, and root scripts for `repo:layout`, `repo:toolchain`, `repo:format`, `repo:lint`, `repo:typecheck`, `repo:test:unit`, `repo:test:integration`, `repo:build`, `repo:security`, `repo:spec`, `repo:docs`, `repo:expo`, `repo:observability`, `repo:release-dry-run`, `api:lint`, `api:generate`, `api:check-drift`, `api:compat`, `db:migration:check`, `tokens:check-drift`, and `flags:contract`.
  - Expected result: `corepack pnpm --version` reports `10.12.1` after install.

- [ ] Create workspace discovery.
  - Write `pnpm-workspace.yaml` including `apps/*`, `packages/*`, and `tools/*`.
  - Do not include `services/core` in pnpm workspace discovery.
  - Create `packages/tsconfig/package.json` and `packages/tsconfig/base.json` so JS/TS packages can extend one shared baseline.
  - Expected result: `corepack pnpm list --depth -1 --json --recursive` and `corepack pnpm repo:workspace:list` list JS/TS apps and packages but not `services/core`.

- [ ] Create required top-level ownership paths.
  - Add app directories named exactly `apps/customer-app`, `apps/picker-app`, `apps/rider-app`, `apps/operator-dashboard`, `apps/admin-dashboard`, `apps/onboarding-wizard`, `apps/owner-portal`, and `apps/customer-web`.
  - Add package directories named exactly `packages/design-tokens`, `packages/ui-rn`, `packages/ui-web`, `packages/feature-flags-ts`, `packages/eslint-config-zapna`, `packages/tsconfig`, `packages/test-utils`, and `packages/release-manifest-schema`.
  - Add `infra`, `scripts`, `tools`, and `security`.
  - Expected result: `corepack pnpm repo:layout --report json` reports no missing required path for these directories.

- [ ] Add baseline package manifests.
  - Every JS/TS app and package `package.json` must include `name`, `version`, `private`, `type`, `owner`, `scripts.lint`, `scripts.typecheck`, `scripts.test`, and `scripts.build`, unless the package type matrix later exempts it.
  - Use `@zapna/<directory-name>` for package names.
  - Web app baselines must prepare for Next.js `15.5.21`, React `19.1.0`, and React DOM `19.1.0`.
  - Mobile app baselines must prepare for Expo SDK 56 stable train or later release-owner-approved stable train.

- [ ] Add CODEOWNERS coverage.
  - Cover `.github/`, `infra/`, `scripts/`, `tools/`, `services/core/`, `packages/api-contracts/`, `packages/api-client-ts/`, `packages/release-manifest-schema/`, Expo app configs, and service deployment config.
  - Use placeholder teams only if the real GitHub teams are not available, but mark them in the gate output as `owner_resolution_pending`.
  - Expected result: missing coverage fails `repo:layout` with owner/action.

- [ ] Add runner and service lock files.
  - Create `.github/ci/runner-images.lock.json` with runner `ubuntu-24.04` and the approved `ghcr.io/zapna/ci-go-node:2026.06.15` image digest field.
  - Create `.github/ci/services.lock.json` with Docker Engine `27.5.1`, Docker Compose `2.32.4`, Postgres `16.8`, and Redis `7.4.2` fixture versions.
  - If the final image digest is not known, fail `repo:toolchain` in report-only mode with a clear `TOOLCHAIN-` code.

- [ ] Implement the first layout/toolchain gate wrappers.
  - Add `tools/repo-layout` to check required paths, package manifest fields, CODEOWNERS coverage, service manifest presence, and workspace discovery.
  - Add `tools/repo-toolchain` to check version pins across `.node-version`, `.go-version`, `package.json`, lockfiles, runner locks, and service locks.
  - Both gates must print one JSON object compatible with `packages/release-manifest-schema/schemas/gate-output.schema.json`.

## Verification Commands

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
corepack pnpm list --depth -1 --json --recursive
corepack pnpm repo:workspace:list
corepack pnpm repo:layout --report json
corepack pnpm repo:toolchain --report json
corepack pnpm repo:typecheck --report json
```

Expected output:

- `repo:layout` exits `0` after required paths and manifests exist.
- `repo:toolchain` exits `0` only when all version pins and runner/service locks are present.
- Any missing digest, owner, manifest field, or workspace path produces a `TOOLCHAIN-` or `V2-001-POLICY-` code and a remediation owner.

## Acceptance Criteria

- [ ] `services/core` exists as a Go-owned path and is not a pnpm workspace package.
- [ ] All active JS/TS packages and apps are discoverable by pnpm.
- [ ] Root pins match V2-001: Node `22.16.0`, pnpm `10.12.1`, TypeScript `5.8.3`, Go `1.26.x`.
- [ ] CODEOWNERS coverage exists for all V2-001 required paths.
- [ ] `repo:layout` and `repo:toolchain` emit schema-valid JSON before exit.
- [ ] No Frappe/POSNext scaffold is introduced for current Phase 0.

## Blockers

- Exact Go `1.26.x` patch must be selected before `.go-version` and `services/core/go.mod` become final.
- CI runner image digest must be approved before `repo:toolchain` can become blocking.
- Exact Expo SDK 56, React Native 0.85, React 19.2, and EAS CLI pin need Mobile release owner confirmation before lockfile finalization.
