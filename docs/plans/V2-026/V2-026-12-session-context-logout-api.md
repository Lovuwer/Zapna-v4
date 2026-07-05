# V2-026 Session Context Logout API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement `/v1/auth/session/context`, `/v1/auth/logout`, and `/v1/auth/logout-all` contracts without creating local session continuation authority.
**Architecture:** Session context validates Kratos session evidence through `ZapnaAuthAdapter` and returns only Zapna-owned public context. Logout paths call the Kratos revocation seam and revoke local device posture, challenges, and tokens through audited idempotent mutations.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, V2-004 problem envelope, V2-004 idempotency, Kratos adapter seam, Postgres authstepup store.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: `POST /v1/auth/session/context`, `POST /v1/auth/logout`, `POST /v1/auth/logout-all`, FR-026-007, FR-026-008, FR-026-019, FR-026-023, Permissions Matrix, Contract Tests
- Depends on: plans 02, 04, 05, 09, and 10

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/session_handlers.go`
- Create: `services/core/internal/authstepup/session_handlers_test.go`
- Create: `services/core/internal/authstepup/logout_handlers_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`

## Tasks

- [ ] Register `POST /v1/auth/session/context` with current Kratos browser/native session evidence auth class and safe OpenAPI metadata.
- [ ] Implement request fields `client_surface` and `device_binding_proof`.
- [ ] Return `actor_id`, `actor_type`, nullable `tenant_id`, `device_binding_id`, `assurance_level`, `capabilities`, and `expires_at`.
- [ ] Ensure the response never includes raw Kratos session IDs, bearer tokens, refresh tokens, cookies, provider payloads, or recovery secrets.
- [ ] Return stable errors `auth.identity_session_invalid`, `auth.identity_reauthentication_required`, `auth.identity_adapter_unavailable`, `auth.device_binding_failed`, and `auth.audit_unavailable`.
- [ ] Register `POST /v1/auth/logout` as a mutating idempotent route requiring `Idempotency-Key`.
- [ ] Implement logout request field `reason`.
- [ ] Revoke current Kratos session evidence through the adapter seam and revoke active local step-up challenges/tokens and device posture for the adapter context.
- [ ] Return `204 No Content` for logout success and exact idempotent replay.
- [ ] Register `POST /v1/auth/logout-all` as a mutating idempotent route requiring `Idempotency-Key`.
- [ ] Implement logout-all request fields `scope`, nullable `target_actor_id`, nullable `case_id`, and `reason`.
- [ ] Require step-up action `session_logout_all` for own-actor logout-all when more than one active device exists.
- [ ] Require case context, `auth.session.revoke_any`, staff proof, step-up action `session_revoke_any`, and audit for platform/support logout-all for another actor.
- [ ] Return `revoked_session_ids` and `already_revoked_session_ids` for logout-all.
- [ ] Add idempotency tests for exact replay, key reuse conflict, per-tenant separation, and concurrent duplicate logout requests.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/httpserver ./internal/idempotency ./internal/api -run "TestSessionContext|TestLogout|TestLogoutAll|TestIdempotency|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm api:generate --report json --spec V2-026
corepack pnpm api:check-drift --report json --spec V2-026
```

Expected output:

- Session context tests pass for active, revoked, expired, downgraded, reused, ambiguous, and unavailable Kratos evidence.
- Logout tests prove local challenges/tokens/device posture revoke and audit writes fail closed.
- OpenAPI/generated client drift gates pass.

## Acceptance Criteria

- [ ] Zapna exposes safe session context without raw Kratos secrets.
- [ ] Logout mutations are idempotent and audited.
- [ ] Logout-all requires step-up when V2-026 requires it.
- [ ] Platform/support logout-all for another actor requires capability, case, staff proof, and audit.
