# V2-026 Registry Generated Metadata Route Diff Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Generate backend/client action metadata, publish the stable auth problem-code source of truth, and enforce route/action drift gates.
**Architecture:** Registry rows are exported into Go guard metadata and TypeScript constants. Stable auth problem codes are exposed through the API contract and generated clients. CI gates reject handwritten protected-action strings, unregistered protected routes, missing adapter metadata, missing route metadata, raw secret examples, unregistered auth codes, and local refresh-token authority.
**Tech Stack:** Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, oasdiff/Spectral-style gate logic in `scripts/repo/api-gate.ts`.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Stable problem codes, FR-026-013, FR-026-014, Release-Cut Build-Start Patch, Step-Up Action Registry, Contract Tests, Acceptance Criteria
- Registry dependency: `docs/plans/V2-026/V2-026-05-step-up-registry-schema-seed.md`
- Existing API gate: `scripts/repo/api-gate.ts`
- Existing TypeScript client package: `packages/api-client-ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/generated_actions.go`
- Create: `services/core/internal/authstepup/generated_actions_test.go`
- Create: `packages/api-client-ts/src/auth-step-up-actions.ts`
- Create: `packages/api-client-ts/src/auth-step-up-actions.test.mjs`
- Modify: `packages/api-client-ts/src/index.ts`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Modify: `tools/storefront-api-usage/src/cli.mjs`
- Modify: `tools/storefront-api-usage/src/storefront-api-usage.test.mjs`
- Create: `packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json`
- Create: `packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json`

## Tasks

- [ ] Add the stable auth problem-code registry with exactly these codes: `auth.rate_limited`, `auth.provider_unavailable_fail_closed`, `auth.device_risk_locked`, `auth.invalid_phone_format`, `auth.unsupported_client_version`, `auth.otp_invalid`, `auth.otp_expired`, `auth.otp_max_attempts`, `auth.otp_risk_denied`, `auth.device_binding_failed`, `auth.audit_unavailable`, `idempotency.key_reuse`, `auth.identity_session_invalid`, `auth.identity_adapter_unavailable`, `auth.identity_reauthentication_required`, `auth.step_up_required`, `auth.step_up_action_not_registered`, `auth.step_up_action_disabled`, `auth.capability_denied`, `auth.step_up_target_not_owned`, `auth.step_up_target_mismatch`, `auth.step_up_fresh_proof_required`, `auth.step_up_fresh_proof_unavailable`, `auth.step_up_nonce_mismatch`, `auth.step_up_proof_invalid`, `auth.step_up_token_consumed`, `auth.step_up_token_expired`, `auth.step_up_unavailable`, `auth.sim_swap_risk`, `auth.recycled_number_risk`, `auth.case_required`, `auth.two_person_required`, `auth.two_person_same_actor_denied`, and `auth.support_recovery_not_approved`.
- [ ] Generate TypeScript problem-code discriminated unions from the stable registry.
- [ ] Add API gate failures for unregistered auth codes in handlers, UI state mappings, rollback docs, logs, tests, fixtures, and generated clients.
- [ ] Add OpenAPI route metadata requirements for `/v1/auth/otp/send`, `/v1/auth/otp/verify`, `/v1/auth/session/context`, `/v1/auth/logout`, `/v1/auth/logout-all`, `/v1/auth/sessions`, `/v1/auth/sessions/{session_id}`, `/v1/auth/step-up/challenges`, `/v1/auth/step-up/challenges/{challenge_id}/verify`, and `/v1/admin/auth-support-recovery/{case_id}/risk-unlock`.
- [ ] Add a registry export format containing `action_key`, `owner_spec_id`, `capability`, `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`, `two_person_policy`, `route_patterns`, `audit_event`, and `registry_version`.
- [ ] Generate Go constants and metadata maps for every initial V2-026 action row.
- [ ] Generate TypeScript constants and discriminated metadata types for every initial V2-026 action row.
- [ ] Add tests proving Go and TypeScript generated action sets match `specs/_step_up_action_registry.md` and the migration seed.
- [ ] Extend route inventory checks so every protected route pattern has a matching registry row.
- [ ] Extend route inventory checks so every active registry route pattern appears in route metadata or is explicitly disabled for downstream route implementation.
- [ ] Add gate failures for handwritten action strings in backend guards, route metadata, tests, and UI/client code outside migration seeds, fixtures, and generated outputs.
- [ ] Add gate failures for unregistered protected routes, missing adapter metadata, raw secret examples, local refresh-token authority, and deferred `account_merge` route metadata.
- [ ] Add build-start route coverage tests for QR and BYO-ERP high-risk action registration planning only, without enabling QR or BYO-ERP route behavior.

## Verification Commands

```powershell
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm api:generate --report json --spec V2-026
corepack pnpm api:check-drift --report json --spec V2-026
corepack pnpm storefront-api:usage --report json --spec V2-026
corepack pnpm repo:typecheck --report json
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs tools/storefront-api-usage/src/storefront-api-usage.test.mjs packages/api-client-ts/src/auth-step-up-actions.test.mjs
Push-Location services/core; go test ./internal/authstepup -run TestGeneratedActions -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- API gate exits `0` only when generated metadata and route inventory match registry rows.
- TypeScript and Go tests prove generated action constants are synchronized.
- Problem-code tests prove generated client unions match the V2-026 table and reject unregistered auth codes.
- A fixture containing `account_merge` or unregistered protected route fails the gate.

## Acceptance Criteria

- [ ] Backend guards and UI/client code consume generated constants, not handwritten action literals.
- [ ] Stable auth problem codes are registered once and consumed by API handlers, clients, UI states, rollback docs, logs, and tests.
- [ ] Every protected route has an active registry row or remains disabled/fail-closed.
- [ ] Every active registry row has route-diff coverage.
- [ ] QR and BYO-ERP build-start work is registration and test planning only, not production execution.
