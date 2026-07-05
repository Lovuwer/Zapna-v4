Reviewer: security-privacy

Verdict: BLOCK_NOT_PRODUCTION_READY

**Findings**

- [P0] Required Cosign/artifact-signature verification is absent from the security gate. V2-001 explicitly requires Cosign for SBOM/image scan and artifact verification, but `APPROVED_SECURITY_SCANNERS` omits it and the test asserts Cosign is not included. Evidence: [V2-001-03 plan](<C:/Users/Joel/Documents/Zapna v3/docs/plans/V2-001-03-ci-security-branch-protection.md:85>), [V2-001 spec](<C:/Users/Joel/Documents/Zapna v3/specs/V2-001-repo-infrastructure-phase-0-scaffold.md:149>), [security-gate.test.mjs](<C:/Users/Joel/Documents/Zapna v3/tools/gate-runner/src/security-gate.test.mjs:14>).

- [P0] CI/scanner runtime trust path is unresolved. The runner image digest is `null`, and CI installs scanners dynamically by version without recorded digest/provenance verification. `repo:toolchain` exits `0` as `report_only_failed`, so this is not production-enforced. Evidence: [runner-images.lock.json](<C:/Users/Joel/Documents/Zapna v3/.github/ci/runner-images.lock.json:7>), [repo-baseline.yml](<C:/Users/Joel/Documents/Zapna v3/.github/workflows/repo-baseline.yml:73>).

- [P0] CODEOWNERS ownership is unresolved and fails open. `CODEOWNERS` uses `@zapna/*` placeholders, while `repo:layout` reports only a warning and exits `0` with `owner_resolution_pending: true`. Evidence: [CODEOWNERS](<C:/Users/Joel/Documents/Zapna v3/CODEOWNERS:1>), [tools/repo-layout/src/lib.mjs](<C:/Users/Joel/Documents/Zapna v3/tools/repo-layout/src/lib.mjs:429>).

- [P0] Branch-protection drift verification is not enforceable. `github:rulesets:verify` hardcodes live GitHub verification as `report_only: true` and exits `0` despite missing admin verification. Evidence: [tools/github-rulesets-verify/src/cli.mjs](<C:/Users/Joel/Documents/Zapna v3/tools/github-rulesets-verify/src/cli.mjs:41>).

- [P1] Artifact privacy scrubbing is not proven on uploaded evidence. The gate only checks one redacted fixture for three field names, while CI uploads gate/security/release evidence directly. It does not scan uploaded artifacts for fake PII fixture values or enforce scrubber application. Evidence: [security-cli.mjs](<C:/Users/Joel/Documents/Zapna v3/tools/gate-runner/src/security-cli.mjs:63>), [repo-baseline.yml](<C:/Users/Joel/Documents/Zapna v3/.github/workflows/repo-baseline.yml:96>).

**Verification Commands**

| Command | Exit | Summary |
| --- | ---: | --- |
| `git status --short` | 0 | Workspace source files remain untracked scaffold; no source edits made by reviewer. |
| `Get-Command gitleaks,osv-scanner,syft,grype,gosec,actionlint,uvx` | 0 | Required local scanner binaries found. |
| `corepack pnpm repo:security --report json` | 0 | Passed, blocking mode, 35 checks passed; Gitleaks, OSV, pnpm audit, license-policy, Syft, Grype, gosec, actionlint, zizmor produced evidence. |
| `corepack pnpm repo:layout --report json` | 0 | Passed with 71 checks, 1 warning; `owner_resolution_pending: true`. |
| `corepack pnpm repo:toolchain --report json` | 0 | `report_only_failed`; runner digest not approved. |
| `corepack pnpm github:rulesets:verify` | 0 | `report_only_failed`; live GitHub ruleset verification requires admin credentials. |
| `corepack pnpm repo:production-ready -- --spec V2-001 --packet docs/release/production-readiness/v2-001/reviewer-packet.md --report json` | 1 | Failed with 30 unresolved production-readiness review blockers. |

**Residual Risks / Open Questions**

- `repo:security` is materially improved and now runs the claimed nine scanners in blocking mode locally, but V2-001 production readiness still requires resolved ownership, trusted CI/scanner provenance, live branch protection verification, and Cosign/artifact-signature coverage.
- The privacy scrubber needs evidence against actual uploaded artifacts, not only a static redacted text fixture.
