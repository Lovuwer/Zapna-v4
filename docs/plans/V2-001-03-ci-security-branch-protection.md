# V2-001 CI Security Branch Protection Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the Phase 0 merge-gate baseline so every pull request can produce schema-valid evidence, enforce CODEOWNERS/security policy, select affected gates deterministically, and verify GitHub branch protection from source-controlled rulesets.
**Architecture:** GitHub Actions calls local gate wrappers. Gate wrappers normalize command results into JSON, affected-change detection chooses a safe subset or full-run fallback, security scanners use pinned config, and branch protection is verified against `.github/rulesets/v2-001-branch-protection.json`.
**Tech Stack:** GitHub Actions, pnpm 10.12.1, Node.js 22.16.0, JSON Schema, Gitleaks 8.27.2, OSV Scanner 2.0.2, pnpm audit, Licensee 9.18.0, Syft 1.25.0, Grype 0.92.0, Cosign 2.4.3, actionlint, gosec.

**2026-07-16 audit compatibility amendment:** npm retired the legacy audit
endpoints used by pnpm 10.x; the authoritative blocker is
[pnpm/pnpm#11265](https://github.com/pnpm/pnpm/issues/11265). Only
`corepack pnpm@11.4.0 --pm-on-fail=ignore audit --json` may use pnpm 11. It
must not install, update the lockfile, run scripts/build/typecheck/workspace
commands, mutate the workspace, or use `--ignore-registry-errors`. Root
`packageManager`, lockfile authority, installs, and all non-audit commands
remain pnpm 10.12.1. Platform/SRE and Security jointly own quarterly and
toolchain-update review; remove the exception when the repository package
manager is approved on a bulk-advisory-capable release or a supported 10.12.1
audit path is restored. Required evidence is the exact JSON audit command,
successful endpoint execution, unchanged package/workspace/lock files, and
tests enforcing the sole-use and non-mutation contract.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming any task, checklist item, command, or plan is complete.
- [ ] Record fresh verification evidence for every command in this plan: command, exit code, pass/fail summary, and artifact path when one is produced.
- [ ] If any required command cannot run, mark this slice `blocked` with the exact missing tool, config, credential, or dependency.
- [ ] After this slice is verified by its implementation agent, hand it to the independent production-readiness review in `docs/plans/V2-001-05-production-readiness-review.md`.
- [ ] The implementation agent cannot self-approve production readiness.

## Owned Files And Directories

- `.github/workflows/repo-baseline.yml`
- `.github/rulesets/v2-001-branch-protection.json`
- `.github/CODEOWNERS`
- `.github/ci/runner-images.lock.json`
- `tools/gate-runner/`
- `tools/affected-change-matrix/`
- `tools/github-rulesets-verify/`
- `packages/release-manifest-schema/schemas/gate-output.schema.json`
- `packages/release-manifest-schema/schemas/ci-evidence.schema.json`
- `packages/release-manifest-schema/examples/gate-output.valid.json`
- `packages/release-manifest-schema/examples/ci-evidence.valid.json`
- `packages/release-manifest-schema/fixtures/gate-output/`
- `packages/release-manifest-schema/fixtures/ci-evidence/`
- `security/osv-scanner.toml`
- `security/license-policy.json`
- `security/grype.yml`
- `security/sbom.yml`
- `security/artifact-scrubbers.yml`
- `security/suppressions/gitleaks.json`
- `security/suppressions/osv.json`
- `security/suppressions/pnpm-audit.json`
- `security/suppressions/license.json`
- `security/suppressions/grype.json`
- `security/fixtures/pii-scrubbing/`
- `docs/release/dependency-policy.schema.json`
- `docs/release/waiver.schema.json`
- `docs/release/spec-lint-allowlist.json`
- `docs/runbooks/security/secret-rotation.md`
- `docs/runbooks/security/dependency-vulnerability.md`
- `docs/runbooks/security/license-exception.md`
- `docs/runbooks/security/image-vulnerability.md`
- `docs/runbooks/release/sbom-generation.md`

## Tasks

- [ ] Define gate output and CI evidence schemas.
  - `gate-output.schema.json` must require `schema_version`, `gate_id`, `status_check_name`, `command`, `exit_code`, `result`, `started_at`, `ended_at`, `duration_ms`, `commit_sha`, `branch`, `ci_run_id`, `correlation_id`, `owner`, `artifacts`, `errors`, and `privacy_classification`.
  - `ci-evidence.schema.json` must collect all gate outputs and uploaded artifacts.
  - Encode exit code classes `0`, `10`, `20`, `30`, `40`, `50`, and `60` with required prefixes `V2-001-POLICY-`, `DRIFT-`, `EVIDENCE-`, `TOOLCHAIN-`, `PROVIDER-`, and `AUTHZ-`.
  - Expected result: `corepack pnpm gate-output:test` validates examples and negative fixtures.

- [ ] Implement `tools/gate-runner`.
  - Wrap every root gate command and print one JSON result before process exit.
  - Collect artifact paths into `ci-evidence.json`.
  - Fail closed when evidence is missing, malformed, or privacy-unclassified.
  - Redact secrets before log output or artifact upload.

- [ ] Implement affected-change detection.
  - Encode path rules for `.github/**`, root manifests, `tools/**`, `scripts/**`, `apps/**`, Expo app paths, `services/core/**`, `packages/api-contracts/**`, `packages/api-client-ts/**`, `packages/design-tokens/**`, `infra/**`, `docs/**`, `specs/**`, and release schema paths.
  - Full-run fallback on detector timeout, parse error, unknown file type, missing owner, missing lockfile mapping, or generated dependency ambiguity.
  - Add tests for path-only changes, dependency-only changes, generated output changes, deleted manifests, renamed packages, unknown files, and provider timeout.
  - Expected result: ambiguous inputs return `affected_detection_result=full_run`.

- [ ] Add `repo-baseline.yml`.
  - Required status checks: `repo-layout`, `repo-format`, `repo-lint`, `repo-typecheck`, `repo-test-unit`, `repo-test-integration`, `api-lint`, `api-check-drift`, `api-compat`, `db-migration-check`, `repo-security`, `repo-spec`, `repo-docs`, `repo-expo`, `repo-build`, `repo-observability`, and `repo-release-dry-run`.
  - Use the local gate runner for each command.
  - Upload gate output, CI evidence, security reports, and test reports as artifacts with privacy classes.
  - Start in report-only mode where V2-001 requires triage before blocking.

- [ ] Add CODEOWNERS and coverage checks.
  - Cover `.github/`, `infra/`, `scripts/`, `tools/`, `services/core/`, `packages/api-contracts/`, `packages/api-client-ts/`, `packages/release-manifest-schema/`, Expo app configs, and service deployment config.
  - Missing coverage must block `repo:layout` or `repo:security` with owner/action.

- [ ] Add security scanner configs and suppression validation.
  - Pin and invoke Gitleaks, OSV Scanner, `pnpm audit`, Licensee, Syft, Grype, and Cosign according to V2-001.
  - Enforce the dated V2-001 audit-only amendment: the exact pnpm 11.4.0
    compatibility command is the sole pnpm 11 use, package-manager authority
    remains 10.12.1, and install/mutation verbs are rejected.
  - Suppressions require scanner, finding ID, artifact/package, owner, reason, compensating control, UTC expiry, issue link, and approver.
  - Expired suppressions fail.
  - Post-merge high-confidence secret findings cannot be suppressed.

- [ ] Add branch protection source of truth.
  - Create `.github/rulesets/v2-001-branch-protection.json` protecting `main` and `release/*`.
  - Require exact status-check names from V2-001.
  - Verify reviews, dismissal rules, bypass restrictions, and rollback PR path.
  - `corepack pnpm github:rulesets:verify` must fail on GitHub UI drift and emit branch-protection evidence.

- [ ] Add privacy and scrubber fixtures.
  - Add fake customer, merchant, location, token, credential, and app-store credential fixtures.
  - `repo:security` must fail if fixture values appear in uploaded reports or manifest examples.
  - Every artifact declares one privacy class: `public_build_metadata`, `internal_operational`, `confidential_security`, or `restricted_secret_response`.

## Verification Commands

```powershell
corepack pnpm gate-output:test
corepack pnpm affected-change-matrix:test
corepack pnpm repo:layout --report json
corepack pnpm repo:security --report json
corepack pnpm github:rulesets:verify
corepack pnpm repo:spec --report json
corepack pnpm repo:docs --report json
corepack pnpm repo:release-dry-run --report json
```

Expected output:

- Every command emits schema-valid gate output.
- Ambiguous affected-change tests select full-run fallback.
- Security fixtures prove secret, dependency, license, SBOM, image, suppression, and scrubber failures block `repo:security`.
- Ruleset verification reports drift until real GitHub rulesets are applied from source control.

## Acceptance Criteria

- [ ] Every V2-001 gate emits `gate-output.schema.json`-valid JSON before exit.
- [ ] `ci-evidence.json` records gate ID, status check, command, exit code, artifact URL/path, owner, retry count, waiver ID, and correlation ID.
- [ ] Branch protection for `main` and `release/*` matches `.github/rulesets/v2-001-branch-protection.json`.
- [ ] Missing CODEOWNERS coverage blocks merge.
- [ ] Secret, dependency, license, SBOM, image, suppression, and scrubber failures block `repo:security`.
- [ ] Affected-change detector defaults to full run on any ambiguity.
- [ ] Report-only rollout has one complete CI run, zero P0/P1 false positives, and Platform/SRE/Security/Release sign-off before blocking mode.

## Blockers

- Real GitHub ruleset apply/verify needs repository admin or API credentials.
- Blocking-mode adoption needs Security and Release/SRE approval after report-only evidence.
- Scanner installation method and binary trust path must be pinned before the security gate becomes blocking.
