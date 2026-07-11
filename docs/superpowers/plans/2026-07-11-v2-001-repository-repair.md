# V2-001 Repository Repair Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace misleading V2-001 scaffold successes with executable, backward-compatible repository and release gates.

**Architecture:** Extend the existing gate-output and workflow foundations. Preserve public commands and downstream contexts, add real checks behind them, and keep unavailable provider evidence fail-closed at production-readiness boundaries.

**Tech Stack:** Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Go 1.26.x, Expo SDK 56, GitHub Actions, Gitleaks, OSV Scanner, Licensee, Syft, Grype, Cosign.

---

### Task 1: Executable repository gates and branch-context compatibility

**Files:**
- Modify: `package.json`
- Modify: `.github/workflows/repo-baseline.yml`
- Modify: `.github/rulesets/v2-001-branch-protection.json`
- Modify: `tools/repo-layout/src/lint-cli.mjs`
- Create: `tools/gate-runner/src/repository-quality-gate.mjs`
- Create: `tools/gate-runner/src/repository-quality-gate.test.mjs`
- Modify: `tools/github-rulesets-verify/src/cli.mjs`
- Create: `tools/github-rulesets-verify/src/cli.test.mjs`

- [ ] Write failing tests proving format, integration, build, spec, and docs cannot return `not_applicable` or unconditional wrapper success.
- [ ] Write a failing ruleset test proving every required context is emitted by `repo-baseline.yml` and that downstream suffixed API contexts remain present.
- [ ] Implement focused format, build, integration, spec-lint, and docs-drift collectors using pinned workspace commands and the common gate-output schema.
- [ ] Expand lint to run direct-transport policy plus package lint scripts without recursively calling the root gate.
- [ ] Add generic `api-lint`, `api-check-drift`, and `api-compat` contexts to CI while preserving V2-004/V2-050 contexts.
- [ ] Make local ruleset/workflow mismatch blocking before optional live GitHub drift verification.
- [ ] Run `node --test tools/gate-runner/src/repository-quality-gate.test.mjs tools/github-rulesets-verify/src/cli.test.mjs` and require zero failures.

### Task 2: Exact toolchain and security enforcement

**Files:**
- Modify: `package.json`
- Modify: `pnpm-lock.yaml`
- Modify: `.github/ci/runner-images.lock.json`
- Modify: `.github/workflows/repo-baseline.yml`
- Modify: `security/scanner-policy.json`
- Modify: `tools/repo-toolchain/src/lib.mjs`
- Modify: `tools/repo-toolchain/src/repo-toolchain.test.mjs`
- Modify: `tools/gate-runner/src/security-gate.mjs`
- Modify: `tools/gate-runner/src/security-gate.test.mjs`

- [ ] Add failing tests for exact Redocly/scanner pins, required runner provenance fields, Licensee, and Cosign inventory.
- [ ] Pin `@redocly/cli` and scanner installation versions to the canonical V2-001 matrix.
- [ ] Validate runner name, tag, digest shape, build date, base-image digest, installed versions, and approval fields; unresolved values remain failed rather than report-only successes.
- [ ] Add Licensee and Cosign evidence checks without pretending an unsigned local fixture is a production artifact.
- [ ] Keep Gitleaks findings blocking and preserve redaction in all reports.
- [ ] Run `node --test tools/repo-toolchain/src/repo-toolchain.test.mjs tools/gate-runner/src/security-gate.test.mjs` and require zero failures.

### Task 3: Runnable Expo workspaces and release validation

**Files:**
- Modify: `apps/customer-app/package.json`
- Modify: `apps/picker-app/package.json`
- Modify: `apps/rider-app/package.json`
- Modify: `apps/customer-app/app.config.ts`
- Modify: `apps/picker-app/app.config.ts`
- Modify: `apps/rider-app/app.config.ts`
- Modify: `pnpm-lock.yaml`
- Modify: `scripts/repo/expo-gate.ts`
- Create: `scripts/repo/expo-gate.v2-001.test.mjs`

- [ ] Add failing fixtures for missing `expo`, `expo-router`, `react`, and `react-native`, fixture project IDs, missing install provenance, and missing EAS development/preview evidence.
- [ ] Add the exact Expo/React/React Native/Router dependencies resolved by the workspace lockfile.
- [ ] Replace fixture project identifiers with environment-bound configuration that fails production validation when real IDs are absent.
- [ ] Make `expo:doctor` invoke workspace-controlled dependency validation rather than re-labeling metadata checks.
- [ ] Preserve BD-001 store submission blocking and existing V2-050 mobile-version-policy checks.
- [ ] Run the targeted Expo tests and `corepack pnpm repo:expo --report json`; structural checks must pass and unavailable external build evidence must remain explicit.

### Task 4: Fail-closed release, observability, and production-readiness evidence

**Files:**
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/launch/smoke.test.mjs`
- Modify: `scripts/repo/release-dry-run.ts`
- Modify: `scripts/repo/release-dry-run.test.mjs`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`
- Add missing V2-001 schemas/examples under `packages/release-manifest-schema/`
- Add missing dashboard definitions under `infra/observability/`

- [ ] Add failing tests proving generic V2-001 smoke cannot hardcode `passed`, fixture candidates cannot count as staging evidence, and provider absence cannot approve production readiness.
- [ ] Require V2-001 command evidence with command, exit code, result, timestamp, artifact path, and checkout binding before reviewer text is considered.
- [ ] Validate the full required dashboard/schema inventory and alert owner/route/runbook fields.
- [ ] Keep local fixture generation available only as explicitly non-production evidence.
- [ ] Verify external blockers yield schema-valid blocking results and never exit-success production approval.
- [ ] Run targeted smoke, release, observability, and production-readiness tests with zero failures.

### Task 5: Restore the root unit invariant and complete review evidence

**Files:**
- Modify: `scripts/repo/source-truth-forbidden-scope-gate.ts`
- Modify: `scripts/repo/source-truth-forbidden-scope-gate.test.mjs`
- Create: `docs/release/production-readiness/v2-001/reviews/2026-07-11-repair-review.md`

- [ ] Add a regression proving explicit “no AI direct publish” exclusions are allowed while active or required AI-direct-publish claims remain blocked.
- [ ] Apply the smallest scanner correction that preserves all V2-032 negative fixtures.
- [ ] Run `corepack pnpm repo:test:unit` and require all tests to pass.
- [ ] Run `go test ./...` in `services/core` and require all packages to pass.
- [ ] Run the complete V2-001 verification command set and record exact exit codes and expected external blockers.
- [ ] Obtain independent spec, security, SRE/release, API/client, mobile, and final production-readiness reviews; resolve all code-owned P0/P1 findings.
- [ ] Commit only files changed in the isolated worktree, push `codex/v2-001-repair`, and open a draft PR against the default branch.
