# Secret Rotation Runbook

## Scope

Use this runbook when Gitleaks, GitHub secret scanning, a human reviewer, or an incident report identifies a committed or logged credential.

## Owners

- Primary: Security
- Support: Platform/SRE for CI secrets and runner credentials
- Approver to reopen gates: Security reviewer recorded in the suppression or incident ticket

## Procedure

1. Treat the credential as exposed. Do not test it by attempting authentication.
2. Identify every location where the credential appears, including git history, gate artifacts, release evidence, logs, and screenshots.
3. Revoke the credential at the provider before creating a replacement.
4. Create a replacement credential with the least privilege required by the existing integration.
5. Store the replacement only in the approved secret store or GitHub Actions secret.
6. Remove the exposed value from tracked files and regenerate affected artifacts.
7. Rotate any downstream tokens that the exposed credential could mint.
8. Run `corepack pnpm repo:security --report json` and attach the resulting gate output plus `artifacts/security/gitleaks.json`.

## Evidence

The closure ticket must include the provider revocation timestamp, replacement secret name, affected paths, scanner artifact paths, gate exit code, and the Security approver.

## Rollback

If the replacement breaks CI or release operations, disable the affected workflow or deployment path. Do not restore the leaked credential.

## Closure Criteria

The issue can close only after the old credential is revoked, the replacement is live, scanner output is clean or formally suppressed, and Security records approval.
