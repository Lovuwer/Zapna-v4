# V2-026 Support Recovery Risk Unlock Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the V2-026 support recovery risk-unlock data contract, API contract, rollback contract, and fail-closed behavior.
**Architecture:** V2-026 owns only the auth risk-unlock portion of support recovery. V2-055 may perform downstream phone/account business changes only after a support recovery case reaches executed state through case context, staff strong proof, two-person approval, target phone hash authorization, session revocation, and audit.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Postgres transactions, V2-004 idempotency, V2-004 problem envelope, authstepup shared guard.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Data Model `auth_support_recovery_case`, `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock`, Support Recovery Case state machine, Permissions Matrix, Failure Modes, E2E Tests, Acceptance Criteria, Rollout support readiness
- Depends on: plans 03, 04, 05, 07, 15, 16, and 17

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- Modify: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Create: `services/core/internal/authstepup/support_recovery.go`
- Create: `services/core/internal/authstepup/support_recovery_test.go`
- Create: `services/core/internal/authstepup/support_recovery_store.go`
- Create: `services/core/internal/authstepup/support_recovery_store_test.go`
- Create: `services/core/internal/authstepup/support_recovery_handlers.go`
- Create: `services/core/internal/authstepup/support_recovery_handlers_test.go`
- Create: `services/core/internal/authstepup/support_recovery_integration_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Create: `ops/runbooks/auth-support-recovery.md`

## Tasks

- [ ] Add `auth_support_recovery_case` table fields `case_id`, `phone_hmac`, nullable `target_actor_id`, `risk_state_before`, `risk_state_after`, nullable `requester_actor_id`, nullable `approver_actor_id`, `status`, `evidence_refs`, `created_at`, `expires_at`, nullable `approved_at`, nullable `executed_at`, nullable `rolled_back_at`, and nullable `rollback_reason`.
- [ ] Add status checks for `opened`, `awaiting_evidence`, `pending_second_approval`, `approved`, `executed`, `denied`, `rolled_back`, and `expired`.
- [ ] Enforce case expiry after 24 hours if not executed.
- [ ] Register `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock`.
- [ ] Implement request fields `risk_state_after`, `reason_code`, and `evidence_refs`.
- [ ] Require platform member capability `support.auth_recovery.risk_unlock`, case assignment, staff strong proof, two-person approval, and step-up action `support_recovery_risk_unlock`.
- [ ] Allow risk lowering only from `support_review`, `recent_port`, or `recycled_suspected` to `clear` or `manual_monitoring`.
- [ ] Deny recovery from `blocklisted`, `dpdp_phone_lock`, or `denied` risk states.
- [ ] Execute case update, phone-risk update, session revocation for recovery-created sessions, and audit in one transaction.
- [ ] Roll back by restoring `risk_state_before` unless a stricter owning state has since been applied, revoke sessions created after `executed_at`, and emit `auth.support_recovery.rolled_back`.
- [ ] If runtime execution is deferred, keep the API contract and route metadata but return stable fail-closed denial or keep the route disabled without executing downstream mutation.
- [ ] Write support runbook for risk unlock, rollback, false positive handling, and evidence collection without requesting raw phone numbers, raw documents, tokens, full IP, or previous account details.
- [ ] Add tests for missing case, unapproved case, same approver, unsupported risk state, audit failure, rollback, and deferred-runtime denial.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
Push-Location services/core; go test ./internal/authstepup ./internal/authz ./internal/audit ./internal/api -run "TestSupportRecovery|TestRiskUnlock|TestSupportRunbook|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestSupportRecoveryIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:docs -- --spec V2-026 --report json
```

Expected output:

- Tests prove support recovery cannot lower forbidden risk states.
- Integration tests prove case, approval, phone risk, session revocation, and audit changes are transactional.
- Docs gate recognizes the support recovery runbook or reports an exact missing docs-gate rule to add in plan 22.

## Acceptance Criteria

- [ ] Support recovery uses V2-026 source-of-truth tables and protected registry actions.
- [ ] Risk unlock requires distinct requester/approver, staff proof, approved case, and audit.
- [ ] Rollback re-locks risk and revokes recovery-created sessions when allowed by current stricter state.
- [ ] Deferred runtime cannot execute downstream recovery mutation.
