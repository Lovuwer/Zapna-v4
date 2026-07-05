# V2-026 Auth Security Event Audit Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the append-only V2-026 auth security event stream and fail-closed audit writer contract.
**Architecture:** `auth_security_event` is the source of truth for auth decisions, support timelines, rollback evidence, and V2-052 export. State-changing auth paths abort when required audit insertion cannot persist.
**Tech Stack:** Postgres 16.8, pgx v5, Go 1.26.4, existing `services/core/internal/audit`, OpenTelemetry correlation fields.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-017, FR-026-020, Data Model `auth_security_event`, Security and Privacy, Observability Audit and Domain Events, Failure Modes, Acceptance Criteria
- Existing audit package: `services/core/internal/audit`
- Existing audit migration baseline: `services/core/migrations/202606280001_v2_004_base_tables.sql`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-idempotency-pattern` when audit payloads reference idempotency.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- Modify: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Create: `services/core/internal/authstepup/security_event.go`
- Create: `services/core/internal/authstepup/security_event_test.go`
- Create: `services/core/internal/authstepup/security_event_integration_test.go`
- Modify: `services/core/internal/audit/audit.go`
- Modify: `services/core/internal/audit/audit_test.go`
- Modify: `services/core/internal/audit/postgres_writer.go`

## Tasks

- [ ] Create `auth_security_event` with safe fields `event_id`, `schema_version`, `event_name`, nullable `tenant_id`, nullable `actor_id`, nullable `session_id`, nullable `device_binding_id`, nullable `phone_hmac`, nullable `ip_hash`, nullable `action_key`, nullable `target_hash`, nullable `case_id`, `request_id`, nullable `idempotency_record_ref_hash`, `result`, `reason_code`, `risk_level`, and `created_at`.
- [ ] Add a check that `schema_version = 'auth-security-event-v1'`.
- [ ] Add an append-only trigger that rejects update and delete.
- [ ] Add indexes for `created_at`, `event_name`, `actor_id`, `tenant_id`, `action_key`, and `case_id`.
- [ ] Add a payload builder for every spec-listed event: `auth.otp.requested`, `auth.otp.verified`, `auth.otp.failed`, `auth.identity_adapter.accepted`, `auth.identity_adapter.denied`, `auth.identity_adapter.reconciled`, `auth.step_up.challenge_created`, `auth.step_up.proof_verified`, `auth.step_up.denied`, `auth.step_up.consumed`, `auth.two_person.requested`, `auth.two_person.approved`, `auth.support_recovery.opened`, `auth.support_recovery.executed`, `auth.support_recovery.rolled_back`, `auth.raw_phone_accessed`, and `auth.registry.changed`.
- [ ] Extend audit scrubber tests to reject raw OTP, raw token, raw phone, full IP, provider secrets, private keys, full addresses, full provider payloads, bearer tokens, refresh tokens, cookies, WebAuthn payloads, and TOTP secrets.
- [ ] Add tests proving audit insertion failure aborts proof dispatch decision, adapter-context mutation, step-up challenge creation, token issuance, token consumption, support recovery execution, and two-person approval execution helpers.
- [ ] Add tests proving `auth.raw_phone_accessed` includes provider and purpose but never includes the phone value.
- [ ] Add tests proving event payloads contain request ID and safe correlation IDs but no raw request or response bodies.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
Push-Location services/core; go test ./internal/audit ./internal/authstepup -run "TestAudit|TestSecurityEvent|TestFailClosed|TestRawPhoneAccess" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestSecurityEventIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-026 --report json
```

Expected output:

- DB gate reports append-only audit table and forbidden-field checks.
- Audit tests pass for every listed event and fail-closed mutation helper.
- Observability gate either passes V2-026 audit schema checks or reports exact missing dashboards/alerts assigned to plan 22.

## Acceptance Criteria

- [ ] `auth_security_event` is append-only and schema-versioned.
- [ ] Audit failure fails closed for all state-changing auth paths named in the spec.
- [ ] Audit rows contain only safe hashes, opaque IDs, enum values, and reason codes.
- [ ] V2-052 export can consume the event stream without raw secrets or raw personal data.
