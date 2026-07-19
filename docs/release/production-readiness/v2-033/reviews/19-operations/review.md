# V2-033 Plan 20 Independent Review

Reviewed source commit: `17ab9292b47b776d9cf8580f3bae1d954a2f3dc6`

Post-review repair commit: `7cd5c9e731afc2a145b01a9ec3492ab5bd3a82ee`

## Findings

### P2: publishable cloud logs exposed an email-derived home path

- Class: `slice_owned`
- Reviewer: GPT-5.6 Luna evidence/security review
- Resolution: the publishable security and readiness logs now use logical
  placeholders. Raw log hashes remain in protected external provenance.
- Focused verification:
  `rg -n '[/]home[/][^/]+_gmail_com' docs/release/production-readiness/v2-033`
  exited `0` under the no-match wrapper.

### P1: signed final review did not bind the ledger and gate artifacts

- Class: `slice_owned`
- Reviewer: Terra architecture/operations review
- Resolution: the detached final-review manifest now requires exact signed
  digests for the verification ledger plus observability, security, and
  forbidden-scope gate artifacts.
- Focused verification:
  `node --experimental-strip-types --test --test-name-pattern="V2-033 signed final review binds the ledger and gate artifacts" scripts/repo/production-readiness.test.mjs`
  passed `1/1`.

The Luna Go review reported no material source finding and approved its bounded
surface. No broad suite or full reviewer cycle was rerun after the two confirmed
repairs, following the requested bounded-review workflow.

## Verdicts

`slice_scope_verdict: BLOCK_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

The slice verdict remains blocked because the independent review was not rerun
after commit `7cd5c9e`; the focused repairs are recorded but are not a substitute
for independent re-approval.

## Verification Reviewed

- Cached affected-package development tests passed for `internal/audit` and
  `internal/importparser`.
- The one final fresh Go lane passed audit, parser, observability, jobs, API,
  and HTTP server packages. DB tests were blocked before execution by absent
  disposable-test database URLs.
- The one final security lane passed 28 checks; seven required scanner
  executables were absent on the worker.
- Production-readiness verifier tests passed `106/106`.
- Exact commands, exit codes, summaries, and scrubbed artifacts are recorded in
  `docs/release/production-readiness/v2-033/verification-commands.json`.

## Residual Blockers

- `external_evidence`: disposable PostgreSQL roles/DSNs, representative signed
  pilot CSV/XLSX, signed V2-029 readiness, signed V2-004 role provisioning, and
  trusted staging rollback evidence.
- `inherited_global`: the worker image lacks Gitleaks, OSV Scanner, Syft, Grype,
  gosec, actionlint, and zizmor/uvx.
- `future_full_spec_gate`: independent re-approval of the repaired Plan 20
  surface and a protected signed Plan 21 attestation.
