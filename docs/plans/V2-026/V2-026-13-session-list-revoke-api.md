# V2-026 Session List Revoke API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement session listing and single-session revocation with own-actor and platform/support case-scoped authorization.
**Architecture:** Own actors can list and revoke their own safe Zapna-local sessions. Platform/support access to another actor requires case context, exact capability, staff proof through registry actions, non-interactive RLS-safe reads, and immutable audit.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Postgres RLS, V2-004 problem envelope, V2-004 idempotency.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: `GET /v1/auth/sessions`, `DELETE /v1/auth/sessions/{session_id}`, Permissions Matrix, Security and Privacy, Permission and Negative Tests, Contract Tests
- Depends on: plans 02, 04, 05, 10, 12, and 16

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for `DELETE /v1/auth/sessions/{session_id}`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/internal/authstepup/session_handlers.go`
- Create: `services/core/internal/authstepup/session_list_test.go`
- Create: `services/core/internal/authstepup/session_revoke_test.go`
- Create: `services/core/internal/authstepup/session_store.go`
- Create: `services/core/internal/authstepup/session_store_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`

## Tasks

- [ ] Register `GET /v1/auth/sessions` with current Kratos session evidence auth and safe query parameters `target_actor_id` and `case_id`.
- [ ] Return safe session/device rows: `session_id`, `device_binding_id`, `client_surface`, `status`, `risk_level`, `created_at`, `last_seen_at`, `expires_at`, and `current`.
- [ ] Allow own-actor session listing without step-up when target actor is current actor.
- [ ] Require case context, capability `auth.session.read_any`, staff proof through action `session_read_any`, and audit for platform reads of another actor.
- [ ] Register `DELETE /v1/auth/sessions/{session_id}` as an idempotent mutating route requiring `Idempotency-Key`.
- [ ] Implement request fields `case_id` and `reason`.
- [ ] Allow own session revocation without step-up unless revoking the current last active device.
- [ ] Require `session_logout_all` proof when own revoke would revoke the current last active device.
- [ ] Require `auth.session.revoke_any`, case context, staff proof through `session_revoke_any`, and audit for revoking another actor session.
- [ ] Return `session_id`, `status`, `revoked_at`, and `already_revoked`.
- [ ] Add tests proving platform member without case cannot read or revoke another actor session.
- [ ] Add tests proving raw Kratos session IDs never appear in paths, responses, logs, audit, or tests.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/authz ./internal/httpserver ./internal/api -run "TestSessionList|TestSessionRevoke|TestCaseRequired|TestCapabilityDenied|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup ./internal/db -run "TestSessionRLS|TestSessionStoreIntegration" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:check-drift --report json --spec V2-026
```

Expected output:

- Handler tests pass for own actor, platform with case, platform without case, missing capability, stale proof, and audit failure.
- RLS tests pass or block with explicit database prerequisite.
- API drift gate recognizes route metadata and generated client types.

## Acceptance Criteria

- [ ] Session reads and revokes use Zapna-local opaque session references only.
- [ ] Cross-actor platform/support paths require capability, case, staff proof, and audit.
- [ ] Interactive admin paths do not bypass RLS.
- [ ] Last-active-device own revoke requires `session_logout_all` proof.
