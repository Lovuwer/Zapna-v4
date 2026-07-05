# V2-001 SRE And Release Re-Review

Reviewer: independent subagent `019f0a46-f5f0-7832-8c52-c5515bee2e24`
Reviewed scope: V2-001 SRE/release controls after local gate fixes
Review date: 2026-06-27

## Verdict

BLOCK_NOT_PRODUCTION_READY

## Blockers

- [P0] `scripts/repo/release-dry-run.ts`: release dry-run writes local fixture manifests and marks missing immutable artifact storage as report-only; no GHCR digest or S3 Object Lock version ID rollback evidence exists.
- [P0] `.github/ci/runner-images.lock.json`: runner image digest is `null`.
- [P0] `tools/gate-runner/src/security-cli.mjs`: security gate does not run Gitleaks, OSV, `pnpm audit`, Licensee, Syft, Grype, or Cosign; scanner trust failures are report-only.
- [P0] `.github/rulesets/v2-001-branch-protection.json` and `tools/github-rulesets-verify/src/cli.mjs`: live GitHub ruleset drift verification is not performed without admin credentials and is report-only.
- [P0] `scripts/repo/observability-gate.ts` and `infra/observability/*`: observability backend provisioning is report-only and dashboards are placeholder/file-presence evidence.
- [P0] `.github/workflows/repo-baseline.yml`: required CI jobs run commands but do not upload gate output, CI evidence, security reports, or test/release artifacts.
- [P0] `tools/repo-layout/src/deferred-gate.mjs` and `tools/gate-runner/src/static-gate-cli.mjs`: required baseline checks still include placeholder/static gates such as `repo:build`, `repo:test:integration`, and `db:migration:check`.
- [P0] `scripts/launch/smoke.ts` and `docs/release/production-readiness/v2-001/evidence/release-manifest.fixture-v2-001.json`: smoke evidence is hardcoded to `passed`, and the manifest links the script rather than an executed smoke artifact.
- [P0] `CODEOWNERS`: ownership uses unresolved `@zapna/*` teams and only warns.

## Evidence Reviewed

- `corepack pnpm repo:toolchain --report json`: exit `0`, result `report_only_failed`, failed `TOOLCHAIN-RUNNER-DIGEST`.
- `corepack pnpm repo:security --report json`: exit `0`, result `report_only_failed`, `7` scanner trust-path failures.
- `corepack pnpm github:rulesets:verify`: exit `0`, result `report_only_failed`, `PROVIDER-GITHUB-RULESET-VERIFY`.
- `corepack pnpm repo:observability --report json`: exit `0`, result `report_only_failed`.
- `corepack pnpm repo:layout --report json`: exit `0`, result `passed`, `owner_resolution_pending: true`.
- `corepack pnpm launch:smoke -- --spec V2-001 --window fixture-v2-001 --env staging --mode rollback --actor-role role:release_owner --request-id fixture-rollback`: exit `0`, hardcoded result `passed`.
