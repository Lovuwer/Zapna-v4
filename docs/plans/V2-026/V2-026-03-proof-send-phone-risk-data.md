# V2-026 Proof Send Phone Risk Data Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the durable proof-send decision, phone-risk, and phone-blocklist contracts that gate Kratos proof dispatch without storing raw phones, raw OTPs, or provider payloads.
**Architecture:** Phone input is normalized by a libphonenumber-compatible parser before HMAC storage. Zapna records only safe send-policy decisions and risk states, while provider dispatch remains behind V2-011 seams and all high-risk provider outages fail closed.
**Tech Stack:** Go 1.26.4, pgx v5, Postgres 16.8, Redis-aware rate-limit helpers, KMS pepper seam, MSG91/Twilio adapter seams, libphonenumber-compatible parser.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-002, FR-026-003, FR-026-005, FR-026-006, FR-026-026, Data Model `auth_proof_send_decision`, `auth_phone_risk`, `auth_phone_blocklist`, Security and Privacy, Failure Modes, Edge Cases, Testing Plan
- Existing policy root: `services/core/internal/ratelimit`
- Existing config root: `services/core/config`

## Mandatory Worker Skills

- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:zapna-india-otp-dlt`.
- [x] Use `superpowers:zapna-pii-scrubber-india`.
- [x] Use `superpowers:zapna-with-tenant`.
- [x] Use `superpowers:zapna-idempotency-pattern` for provider callbacks and replayable proof-send mutations.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202606290054_v2_026_phone_risk_data.sql`
- Create: `services/core/migrations/202606290055_v2_026_phone_digest_constraints.sql`
- Modify: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Create: `services/core/internal/authstepup/phone_normalizer.go`
- Create: `services/core/internal/authstepup/phone_normalizer_test.go`
- Create: `services/core/internal/authstepup/proof_send_decision.go`
- Create: `services/core/internal/authstepup/proof_send_decision_test.go`
- Create: `services/core/internal/authstepup/phone_risk.go`
- Create: `services/core/internal/authstepup/phone_risk_test.go`
- Create: `services/core/internal/authstepup/phone_blocklist.go`
- Create: `services/core/internal/authstepup/phone_blocklist_test.go`
- Create: `services/core/internal/authstepup/phone_risk_integration_test.go`

## Tasks

- [x] Add `auth_proof_send_decision` with safe fields from the spec, including `kratos_flow_ref_hash`, nullable `tenant_id`, nullable `actor_id`, `phone_hmac`, `purpose`, `channel`, `status`, nullable `provider_message_ref_hash`, `risk_decision_id`, `created_at`, and `expires_at`.
- [x] Add enum checks for purposes `login`, `step_up`, `phone_change`, and `account_recovery`.
- [x] Add enum checks for channels `sms`, `whatsapp`, `none_suppressed`, and `none_denied`.
- [x] Add enum checks for send decision statuses `created`, `queued`, `sent`, `suppressed`, `risk_denied`, `provider_unavailable`, `flow_completed`, and `expired`.
- [x] Add `auth_phone_risk` with `phone_hmac`, `risk_state`, `risk_reasons`, `source`, nullable `effective_until`, and `last_checked_at`.
- [x] Add enum checks for risk states `clear`, `manual_monitoring`, `recent_port`, `recycled_suspected`, `blocklisted`, `dpdp_phone_lock`, `provider_unknown`, `support_review`, and `denied`.
- [x] Add enum checks for sources `msg91_hlr`, `manual`, `support_recovery`, `dpdp_erasure_pipeline`, `fraud_signal`, `phone_change`, and `provider_outage`.
- [x] Add `auth_phone_blocklist` with `phone_hmac`, `reason`, nullable `blocked_by_actor_id`, nullable `case_id`, `blocked_at`, and nullable `expires_at`.
- [x] Add blocklist reason checks for `fraud`, `abuse`, `chargeback`, `dpdp_erasure`, `manual_security`, and `recycled_number`.
- [x] Add dependency approval evidence for the libphonenumber-compatible parser: license review, provenance check, vulnerability/SBOM scan, and India/MSG91 normalization vector tests.
- [x] Implement phone normalization that accepts supported E.164 Indian vectors and rejects invalid shapes after parser normalization.
- [x] Add tests proving custom regex checks only reject obvious malformed input before parser normalization and never become the E.164 authority.
- [x] Add tests proving blocklisted phones receive the same public send response shape as accepted non-error paths while no provider message is sent.
- [x] Add tests proving provider timeout and 5xx set `provider_unknown` or `provider_unavailable` and deny high-risk proof flow.
- [x] Add tests proving support recovery cannot lower `blocklisted`, `dpdp_phone_lock`, or `denied` risk states.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
Push-Location services/core; go test ./internal/authstepup ./internal/ratelimit ./internal/db -run "TestPhone|TestProofSend|TestRisk|TestBlocklist|TestProvider" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestPhoneRiskIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-026 --report json
```

Expected output:

- Migration gate reports proof-send and phone-risk tables present with no raw phone, raw OTP, raw provider payload, or raw token columns.
- Unit tests pass for parser normalization, HMAC storage, non-disclosing responses, risk matrix decisions, and provider fail-closed behavior.
- Integration test passes or blocks with explicit missing database evidence.

## Acceptance Criteria

- [ ] OTP send decisions are rate/risk-gated before account lookup.
- [ ] Raw phone values are normalized then HMACed before auth-table storage.
- [ ] Raw OTP values are never stored.
- [ ] Provider metadata is reduced to safe hashes, provider class, status, and error class.
- [ ] Number-intelligence and proof-provider outage fail closed for high-risk auth paths.
