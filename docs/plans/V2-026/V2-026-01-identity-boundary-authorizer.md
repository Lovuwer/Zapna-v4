# V2-026 Identity Boundary Authorizer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Define the Zapna-owned identity adapter and authorization seams that hide Kratos internals and keep Postgres capabilities as the V2 authorization source of truth.
**Architecture:** `ZapnaAuthAdapter` validates safe Kratos session evidence and returns a Zapna auth context. `Authorizer` reads local capability grants and exposes capability checks without relying on role display names or external IAM decisions.
**Tech Stack:** Go 1.26.4, pgx v5, Postgres 16.8, V2-004 request context/RLS helpers, Ory Kratos boundary interfaces, existing `services/core/internal/authz` package.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: External Identity Boundary, Release-Cut Build-Start Patch, Roles and Capabilities, Source of Truth and Ownership, FR-026-004, FR-026-007, FR-026-008, FR-026-015, FR-026-016, FR-026-023
- Existing files: `services/core/internal/authz/capability.go`, `services/core/internal/authz/object_predicate.go`, `services/core/internal/db/tenant_context.go`, `services/core/internal/audit/audit.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/adapter.go`
- Create: `services/core/internal/authstepup/adapter_test.go`
- Create: `services/core/internal/authstepup/authorizer.go`
- Create: `services/core/internal/authstepup/authorizer_test.go`
- Create: `services/core/internal/authstepup/context.go`
- Create: `services/core/internal/authstepup/context_test.go`
- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authz/object_predicate.go`

## Tasks

- [ ] Add `ActorType` values `customer`, `tenant_member`, `platform_member`, and `service` to the authstepup package.
- [ ] Define `KratosEvidence` with only safe fields: `kratos_identity_id`, raw `kratos_session_id` as transient adapter input, `assurance_level`, `auth_time`, `authenticated_at`, `expires_at`, `active_methods`, and `identity_state`.
- [ ] Define `AuthContext` with `actor_id`, `actor_type`, optional `tenant_id`, `kratos_session_id_hash`, Zapna-local `session_id`, `device_binding_id`, `assurance_level`, `proof_methods`, `capabilities`, and safe denial reason.
- [ ] Add `ZapnaAuthAdapter` interface methods for validating Kratos evidence, mapping one Kratos identity to one Zapna actor, binding tenant/platform membership, binding device posture, setting tenant context, and emitting safe audit events.
- [ ] Add `Authorizer` interface methods for current capability snapshot, case-scoped capability lookup, tenant-scoped capability lookup, and exact capability check.
- [ ] Extend authz tests so display role strings without matching capability fail.
- [ ] Add adapter tests for missing, expired, revoked, downgraded, reused, unavailable, and ambiguous Kratos evidence returning stable safe denial reasons.
- [ ] Add tests proving raw Kratos session IDs are accepted only as transient adapter input and never appear in `AuthContext`, logs, audit payloads, or JWT-facing session fields.
- [ ] Add tests proving Kratos AAL2 or recent MFA evidence is proof evidence only and never authorizes protected action execution without registry, capability, target, tenant, device, phone risk, nonce, token state, and audit checks.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/authz -run "TestAdapter|TestAuthorizer|TestAuthContext|TestRequireCapability|TestEvaluateObjectPredicate" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/api ./internal/audit ./internal/db ./internal/authz ./internal/authstepup -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-026 --report json
```

Expected output:

- Auth adapter and authorizer tests pass.
- Tests prove there is no second Zapna refresh-token/session-continuation authority.
- Security gate reports no raw Kratos session IDs, raw bearer tokens, raw refresh tokens, cookies, OTPs, recovery secrets, WebAuthn payloads, TOTP secrets, or provider payloads in V2-026 artifacts.

## Acceptance Criteria

- [ ] Storefront API consumes `ZapnaAuthAdapter` and `Authorizer` contracts rather than Kratos internals.
- [ ] Capabilities, not display roles, are the source of authorization decisions.
- [ ] Kratos session evidence is denied fail-closed for missing, expired, revoked, downgraded, reused, unavailable, or ambiguous states.
- [ ] Tenant context is derived from adapter mapping, target lookup, or platform case context, never from client input alone.
- [ ] No external IAM engine is introduced as the source of truth for protected-action execution.
