# V2-026 OTP Send Verify API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the `/v1/auth/otp/send` and `/v1/auth/otp/verify` Zapna API contracts around Kratos proof flows.
**Architecture:** OTP send is a Zapna pre-check and send-policy gate before Kratos or V2-011 provider dispatch. OTP verify completes Kratos proof handoff and returns safe Zapna identity context without local OTP verification or raw proof persistence.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, V2-004 problem envelope, V2-004 request IDs, V2-004 idempotency where mutation applies, Kratos proof-flow seam, MSG91/Twilio provider seams.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: API Contract stable problem codes, `POST /v1/auth/otp/send`, `POST /v1/auth/otp/verify`, Permissions Matrix, Security and Privacy, Failure Modes, E2E Tests
- Depends on: plans 03, 04, 09, and 10

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-india-otp-dlt`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/otp_handlers.go`
- Create: `services/core/internal/authstepup/otp_handlers_test.go`
- Create: `services/core/internal/authstepup/otp_contract_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`

## Tasks

- [ ] Register `POST /v1/auth/otp/send` with public auth class, request ID propagation, route metadata, `auth.otp.requested` audit event, and stable problem codes.
- [ ] Implement request fields `phone_e164`, `purpose`, optional `tenant_hint`, `register_if_missing`, and `client_surface`.
- [ ] Return `202` with `proof_flow_ref`, `delivery_hint = "if_allowed"`, `expires_in_seconds`, and `retry_after_seconds` for accepted and suppressed non-error paths.
- [ ] Return stable errors `auth.rate_limited`, `auth.provider_unavailable_fail_closed`, `auth.device_risk_locked`, `auth.invalid_phone_format`, and `auth.unsupported_client_version`.
- [ ] Ensure rate-limit and phone-risk checks run before account lookup.
- [ ] Ensure unknown phone, known phone, and blocklisted phone responses have matching public response shape and timing envelope.
- [ ] Register `POST /v1/auth/otp/verify` with public login flow support and session-required support for step-up or phone change verification.
- [ ] Implement request fields `proof_flow_ref`, `otp_code`, and `device_binding_proof` without storing raw OTP or raw proof payload.
- [ ] Return safe login response `identity_context.actor_id`, `actor_type`, `assurance_level`, `risk_level`, and `expires_at`.
- [ ] Return stable errors `auth.otp_invalid`, `auth.otp_expired`, `auth.otp_max_attempts`, `auth.otp_risk_denied`, `auth.device_binding_failed`, `auth.identity_adapter_unavailable`, and `auth.audit_unavailable`.
- [ ] Add tests proving Zapna does not implement local OTP verification authority and accepts only Kratos proof evidence.
- [ ] Add tests proving audit failure aborts proof send-policy and proof handoff mutation.
- [ ] Add latency instrumentation and tests for OTP send p95 `<= 250 ms` excluding provider dispatch enqueue and Kratos proof handoff p95 `<= 200 ms` excluding Kratos provider time.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/httpserver ./internal/api -run "TestOTP|TestOpenAPI|TestServerAuthRoutes" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm api:generate --report json --spec V2-026
corepack pnpm api:check-drift --report json --spec V2-026
corepack pnpm repo:test:unit --report json
```

Expected output:

- Handler tests pass for happy path, unknown phone parity, registered phone parity, blocklisted phone suppression, invalid phone, provider outage, audit outage, and device proof failure.
- OpenAPI exposes both routes and all stable problem codes.
- Generated clients compile with typed OTP request/response shapes.

## Acceptance Criteria

- [ ] OTP send performs rate-limit and risk checks before account lookup.
- [ ] OTP send response does not disclose account existence.
- [ ] Zapna stores no raw OTP and no raw proof payload.
- [ ] Kratos proof verification is the source of proof truth.
