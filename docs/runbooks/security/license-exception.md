# License Exception Runbook

## Scope

Use this runbook when the license-policy gate flags an unapproved or denied license.

## Owners

- Primary: Security
- Required approver: Legal or the delegated licensing owner
- Support: package owner from CODEOWNERS

## Procedure

1. Record the package or artifact, version, license identifier, dependency path, and reason it is needed.
2. Check whether an allowed alternative can replace the dependency without changing V2-001 scope.
3. If the license is denied, remove or replace the dependency. Denied licenses cannot be suppressed for production readiness without Legal approval recorded in the ticket.
4. If an exception is approved, add a suppression entry with scanner, finding ID, package or artifact, owner, reason, compensating control, UTC expiry, issue link, and approver.
5. Run `corepack pnpm repo:security --report json` and attach `artifacts/security/license-policy.json`.

## Evidence

The closure ticket must include the license text source, Legal or Security approval, the suppression expiry, and the gate output.

## Rollback

If approval is revoked or expires, remove the dependency or revert the change that introduced it before the next release candidate.

## Closure Criteria

The exception is valid only while the suppression is unexpired and references an active approval issue.
