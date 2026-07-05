# V2-026 Client Security Analytics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement client-side V2-026 secure storage constraints, typed step-up states, and safe analytics payload schemas without owning screen layout.
**Architecture:** Web and Expo clients consume generated API types and generated step-up constants. Native clients store Kratos native session tokens and Zapna device secrets only in approved OS secure storage; web clients use secure httpOnly SameSite cookies for secrets and JavaScript-readable storage only for non-secret retry/challenge display state.
**Tech Stack:** TypeScript 5.8.3, Expo app roots, generated API client package, existing `packages/ui-rn` and `packages/ui-web` packages, app-specific secure storage adapters.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Assumptions native/web storage, UI/UX Requirements, Client Analytics, Mobile and Web Security Tests, Acceptance Criteria
- Depends on: plans 06, 11, 14, 15, and 16

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `apps/customer-app/src/security/secure-auth-storage.ts`
- Create: `apps/customer-app/src/security/secure-auth-storage.test.ts`
- Create: `apps/picker-app/src/security/secure-auth-storage.ts`
- Create: `apps/picker-app/src/security/secure-auth-storage.test.ts`
- Create: `apps/rider-app/src/security/secure-auth-storage.ts`
- Create: `apps/rider-app/src/security/secure-auth-storage.test.ts`
- Create: `apps/customer-web/src/auth/step-up-state.ts`
- Create: `apps/customer-web/src/auth/step-up-state.test.ts`
- Create: `apps/owner-portal/src/auth/step-up-state.ts`
- Create: `apps/owner-portal/src/auth/step-up-state.test.ts`
- Create: `apps/operator-dashboard/src/auth/step-up-state.ts`
- Create: `apps/operator-dashboard/src/auth/step-up-state.test.ts`
- Create: `packages/api-client-ts/src/auth-analytics.ts`
- Create: `packages/api-client-ts/src/auth-analytics.test.mjs`

## Tasks

- [ ] Define typed client states for `auth.step_up_required`, `auth.step_up_unavailable`, `auth.step_up_action_disabled`, `auth.provider_unavailable_fail_closed`, `auth.recycled_number_risk`, `auth.step_up_token_consumed`, and `auth.step_up_token_expired`.
- [ ] Ensure proof method selection renders only methods returned by challenge response metadata.
- [ ] Ensure provider-unavailable state respects server `Retry-After` and does not create repeated fast retry loops.
- [ ] Ensure support-review/recycled-number state does not reveal previous account details.
- [ ] Ensure expired or consumed token state restarts challenge rather than retrying token consume.
- [ ] Add accessibility state contract tests for OTP input labeling, error summary focus, countdown, resend disabled state, and high text scale metadata.
- [ ] Implement native secure-storage adapter tests proving Kratos native session tokens and Zapna device secrets are stored only behind approved OS-backed secure storage.
- [ ] Add local-cache tests rejecting raw OTP, raw token, raw phone, nonce, target ID, WebAuthn payload, TOTP value, and full provider error values.
- [ ] Add offline high-risk action queue tests proving protected mutations cannot queue without a fresh online challenge.
- [ ] Define safe analytics event builders for `auth_step_up_required_shown`, `auth_step_up_challenge_started`, `auth_step_up_proof_submitted`, `auth_step_up_completed`, `auth_step_up_failed`, and `auth_support_recovery_shown`.
- [ ] Reject analytics payloads containing raw OTP, token, phone, target ID, nonce, WebAuthn payload, TOTP value, previous account detail, raw provider error, or existence hints.
- [ ] Ensure analytics failure drops best-effort event and never blocks auth decisions.

## Verification Commands

```powershell
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm api:check-drift --report json --spec V2-026
```

Expected output:

- Typecheck passes across affected app and package workspaces.
- Unit tests prove secure storage and analytics schemas reject raw secrets and personal data.
- API drift confirms generated auth problem code types remain synchronized.

## Acceptance Criteria

- [ ] V2-026 clients expose typed states for API problem codes without adding bypass UI.
- [ ] Native secrets use approved OS secure storage only.
- [ ] Web-accessible storage contains only non-secret retry and challenge display state with expiry.
- [ ] Client analytics payloads contain only the approved safe fields.
