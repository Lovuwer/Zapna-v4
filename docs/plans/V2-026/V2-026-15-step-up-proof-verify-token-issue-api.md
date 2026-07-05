# V2-026 Step-Up Proof Verify Token Issue API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement `POST /v1/auth/step-up/challenges/{challenge_id}/verify` and durable token issuance.
**Architecture:** Proof verification accepts only fresh Kratos proof evidence or accepted adapter assurance for the same session and device that created the challenge. Token issuance writes durable challenge/token state before returning a compact step-up JWT.
**Tech Stack:** Go 1.26.4, pgx v5, Postgres transactions, JOSE signer, Kratos proof evidence seam, V2-004 problem envelope.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-010, FR-026-011, FR-026-022, `POST /v1/auth/step-up/challenges/{challenge_id}/verify`, Step-up nonce contract, Step-up JOSE signing profile, Negative Tests
- Depends on: plans 04, 05, 08, 10, and 14

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- Modify: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Create: `services/core/internal/authstepup/proof_verify.go`
- Create: `services/core/internal/authstepup/proof_verify_test.go`
- Create: `services/core/internal/authstepup/token_store.go`
- Create: `services/core/internal/authstepup/token_store_test.go`
- Create: `services/core/internal/authstepup/proof_verify_handlers.go`
- Create: `services/core/internal/authstepup/proof_verify_handlers_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`

## Tasks

- [ ] Add `auth_step_up_token` table fields from the spec, including `jti_hash`, `challenge_id`, `action_key`, `capability`, `registry_version`, nullable `session_id`, nullable `device_binding_id`, nullable `tenant_id`, `target_hash`, `challenge_nonce_hash`, `status`, `issued_at`, `expires_at`, nullable `consumed_at`, and nullable `consuming_request_id`.
- [ ] Add token status checks for `issued`, `consumed`, `expired`, and `revoked`.
- [ ] Add partial index on unexpired issued tokens for cleanup.
- [ ] Register `POST /v1/auth/step-up/challenges/{challenge_id}/verify`.
- [ ] Implement request fields `proof_method`, `proof_evidence_ref`, and `challenge_nonce`.
- [ ] Verify current adapter context belongs to the same session and device that created the challenge.
- [ ] Verify proof evidence was completed after challenge creation and before challenge expiry.
- [ ] Verify proof method class matches the registry proof policy.
- [ ] Verify challenge nonce hash matches stored hash and later JWT `nonce_hash`.
- [ ] Recheck current capability, session state, device state, phone risk, registry row, and disabled row state before token issue.
- [ ] Deny base-session-only token issue with `auth.step_up_fresh_proof_required`.
- [ ] Deny wrong proof, old proof, provider outage, disabled action, nonce mismatch, audit failure, wrong session, and wrong device with stable problem codes.
- [ ] Write challenge `proof_verified`, token row, audit event, and idempotency response in one transaction before returning JWT.
- [ ] Return `step_up_token`, `action_key`, `expires_in_seconds`, and safe `token_claims` containing `aud`, `capability`, `target_hash`, and `nonce_hash`.
- [ ] Add tests proving raw OTP, TOTP, WebAuthn payloads, proof provider payloads, and raw tokens are not persisted or logged.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
Push-Location services/core; go test ./internal/authstepup ./internal/httpserver ./internal/api -run "TestProofVerify|TestTokenIssue|TestNonce|TestTokenSigner|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestTokenStoreIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-026
```

Expected output:

- Tests pass for proof replay, stale proof, same-session/device requirement, disabled row, nonce mismatch, and audit failure.
- DB integration proves token row and challenge row are durable before JWT response.
- API lint reports verify endpoint response and stable problem codes.

## Acceptance Criteria

- [ ] Token issuance requires fresh proof after challenge creation.
- [ ] Token rows are durable, nonce-bound, action-bound, capability-bound, target-bound, tenant-bound, session-bound, and device-bound.
- [ ] Raw proof material is never persisted.
- [ ] Disabled registry row prevents token issuance.
