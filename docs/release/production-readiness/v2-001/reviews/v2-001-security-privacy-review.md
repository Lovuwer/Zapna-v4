# V2-001 Security And Privacy Review

Reviewer: independent subagent `019f0a30-7204-7cb0-8c81-d4528c8d16b3`
Reviewed scope: V2-001 security, privacy, CODEOWNERS, scanner, suppression, and artifact scrubber surfaces
Review date: 2026-06-27

## Verdict

BLOCK_NOT_PRODUCTION_READY

## Blockers

- [P0] `tools/gate-runner/src/security-cli.mjs`: `repo:security` does not run Gitleaks, OSV, `pnpm audit`, Licensee, Syft, Grype, or Cosign; it reports scanner trust paths as report-only.
- [P0] `CODEOWNERS`: CODEOWNERS uses unresolved `@zapna/*` teams, and the layout gate only warns with `owner_resolution_pending: true`.
- [P0] `scripts/repo/production-readiness-gate.ts`: production-readiness review failures were report-only at review time, so missing reviews and unresolved blockers exited successfully.
- [P1] `tools/gate-runner/src/security-cli.mjs`: suppression validation only checked expiry and did not enforce finding ID, package/artifact, owner, reason, compensating control, UTC expiry, issue link, and approver.
- [P1] `security/artifact-scrubbers.yml`: artifact scrubber coverage is too narrow and is not proven applied to uploaded artifacts.
- [P1] `docs/runbooks/security/secret-rotation.md`, `dependency-vulnerability.md`, `license-exception.md`, `image-vulnerability.md`: security runbooks are too minimal for production operation.

## Evidence Reviewed

- `corepack pnpm repo:security --report json`: exit `0`, result `report_only_failed`, seven scanner trust failures.
- `corepack pnpm repo:layout --report json`: exit `0`, `owner_resolution_pending: true`.
- `corepack pnpm repo:production-ready -- --spec V2-001 --packet docs/release/production-readiness/v2-001/reviewer-packet.md --report json`: exit `0` at review time, result `report_only_failed`.
- Scoped secret/PII scan of V2-001 security/release surfaces found no obvious raw secret or PII values, but required scanner evidence was missing.
