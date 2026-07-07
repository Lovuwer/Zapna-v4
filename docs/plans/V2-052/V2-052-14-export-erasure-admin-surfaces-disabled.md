# V2-052 Export Erasure Admin Surfaces Disabled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep production erasure, export, admin/support, compliance query execution, and sealed artifact download surfaces disabled.
**Architecture:** Can-do-now work may define fail-closed contracts and blocked states. Production surfaces must wait for consumer specs, V2-026 proof evidence, V2-030 UI state contracts, V2-051 events, and approval records.
**Tech Stack:** Future V2-027, V2-030, V2-053, V2-061, V2-026, V2-051 integrations.

---

## Status

`DISABLED`

## Blockers

- V2-027 erasure production integration and GATE-052-008.
- V2-053 and V2-061 export production integration and GATE-052-009.
- V2-030 admin UI/support workflow contract and GATE-052-010.
- V2-026 protected-action registry evidence and GATE-052-006.
- V2-051 event schema evidence and GATE-052-007.

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before changing any surface behavior.
- [ ] Use `superpowers:requesting-code-review` for API/admin/support changes.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for every response, fixture, support artifact, query result, and download contract.
- [ ] Use `superpowers:zapna-idempotency-pattern` for mutating requests and replay-safe workflow commands.
- [ ] Use `superpowers:zapna-with-tenant` for tenant-scoped access.

## Scope Guard

- [ ] Do not implement production erasure or minimization calls from V2-027.
- [ ] Do not implement customer or tenant export packaging from V2-053 or V2-061.
- [ ] Do not implement cross-tenant compliance query execution or compliance exports.
- [ ] Do not implement sealed artifact downloads.
- [ ] Do not implement production admin/support mutation surfaces.
- [ ] Do not expose raw audit payloads, raw query payloads, raw object locators, support notes, phone, email, address, GPS, PAN, Aadhaar, OTP, token, or private key material.

## Activation Criteria

- [ ] Consumer specs define accepted API contracts, fixtures, permissions, protected actions, state transitions, and denial behavior.
- [ ] V2-030 admin/support surfaces display blocked states and cannot mutate policy, hold, query, artifact, or job state outside V2-052 APIs.
- [ ] V2-026 and V2-051 evidence exists for protected actions and event schemas.
- [ ] Independent reviewers approve the production scope.

## Verification Commands

```powershell
corepack pnpm api:lint --report json --spec V2-052
corepack pnpm api:compat --report json --spec V2-052
Push-Location services/core; go test ./internal/retention -run "TestDisabledSurfaces|TestComplianceQueryBlocked|TestArtifactDownloadBlocked" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Surface tests prove blocked responses and safe denial audit behavior.
- API gates reject production routes that lack proof, idempotency, audit, and disabled-state contracts.

## Acceptance Criteria

- [ ] Erasure, export, admin/support, compliance query execution, and download surfaces remain disabled.
- [ ] Any exposed contract returns safe blocked states until dependencies and approvals close.
