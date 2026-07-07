# V2-001 Security And Privacy Re-Review

Reviewer: independent subagent `019f0a47-234c-7473-a88f-8ce8516407d9`
Reviewed scope: V2-001 security/privacy controls after local gate fixes
Review date: 2026-06-27

## Verdict

BLOCK_NOT_PRODUCTION_READY

## Blockers

- [P0] `tools/gate-runner/src/security-cli.mjs` and `tools/gate-runner/src/lib.mjs`: `repo:security` does not run required scanners and converts all seven scanner trust-path failures to report-only exit `0`.
- [P0] `CODEOWNERS` and `tools/repo-layout/src/lib.mjs`: CODEOWNERS uses unresolved `@zapna/*` teams and the layout gate only warns.
- [P0] `tools/github-rulesets-verify/src/cli.mjs` and `.github/rulesets/v2-001-branch-protection.json`: live branch-protection drift verification is not enforceable without admin credentials and is report-only.
- [P0] `.github/ci/runner-images.lock.json`: CI runner image digest is `null`, so the runtime trust path is unresolved.
- [P1] `tools/gate-runner/src/security-cli.mjs`, `docs/release/dependency-policy.schema.json`, and `docs/release/waiver.schema.json`: suppression/dependency/waiver validation is too weak for production security policy.
- [P1] `security/artifact-scrubbers.yml` and `.github/workflows/repo-baseline.yml`: artifact scrubbing covers only three field names and CI does not upload privacy-classified gate/security artifacts.
- [P1] `docs/runbooks/security/secret-rotation.md`, `dependency-vulnerability.md`, `license-exception.md`, and `image-vulnerability.md`: security runbooks are not production operating procedures for incident handling, evidence, rollback, ownership, and escalation.

## Evidence Reviewed

- `corepack pnpm repo:security --report json`: exit `0`, result `report_only_failed`, summary `24` passed and `7` scanner trust-path failures.
- `corepack pnpm repo:layout --report json`: exit `0`, result `passed`, `owner_resolution_pending: true`.
- `corepack pnpm github:rulesets:verify`: exit `0`, result `report_only_failed`, error `PROVIDER-GITHUB-RULESET-VERIFY`.
- `corepack pnpm repo:toolchain --report json`: exit `0`, result `report_only_failed`, error `TOOLCHAIN-RUNNER-DIGEST`.
