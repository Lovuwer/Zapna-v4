# V2-052 Redaction Helpers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add reusable redaction helpers and fixtures for V2-052 audit events, retention decisions, and legal-hold workflow payloads.
**Architecture:** A focused redaction package exposes deterministic safe summaries, hashes, and denylist validation while delegating existing unsafe-value checks to `services/core/internal/audit`. Tests use synthetic Indian PII and fake provider/object data only.
**Tech Stack:** Go 1.26.4, existing audit validators, table-driven tests.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Required sections: Safe Audit Fields, Redaction fixtures in Testing Plan, Observability privacy constraints
- Existing audit validator: `services/core/internal/audit/audit.go`
- Plan dependency: `docs/plans/V2-052/V2-052-02-safe-audit-writer.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed test.

## Owned Files And Directories

- Create: `services/core/internal/retention/redaction.go`
- Create: `services/core/internal/retention/redaction_test.go`
- Modify: `services/core/internal/audit/audit.go` only if existing validation needs a reusable exported helper.
- Modify: `services/core/internal/audit/audit_test.go` only for shared unsafe-field regression coverage.

## Tasks

- [ ] Write failing tests for `SafeHash(kind, value)` that require deterministic `sha256:` output and reject empty `kind`.
- [ ] Write failing tests for `BuildSafeSummary` that allow only approved keys: `class_key`, `policy_version`, `source_kind`, `source_name`, `reason_code`, `decision_id`, `case_id_hash`, `subject_hash`, `row_reference_hash`, `actor_hash`, `count`, and `result`.
- [ ] Write failing tests that reject fake `+919876543210`, `joel@example.test`, `560001`, `123456` OTP, bearer tokens, cookies, Razorpay-like provider strings, raw object keys, raw object URLs, and full support-note text.
- [ ] Implement redaction helpers that return safe hashes or safe enum/count summaries and never return raw input values for sensitive categories.
- [ ] Add tests proving nested maps, arrays, structs, and byte slices cannot bypass unsafe-field checks.
- [ ] Add tests proving generated fixtures use fake values only and do not contain real secrets, tokens, production object names, or real personal data.
- [ ] Add a small package-level doc comment that states the helpers are for safety validation and are not legal retention approval.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/retention ./internal/audit -run "TestRedaction|TestSafeSummary|TestUnsafeAudit" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Redaction tests pass for safe hash output, safe summary keys, nested rejection, and synthetic PII denial.
- Existing audit unsafe-field tests still pass.

## Acceptance Criteria

- [ ] V2-052 has reusable redaction helpers for audit, retention decision, and legal-hold payload builders.
- [ ] Tests cover fake Indian phone numbers, addresses, OTPs, tokens, provider payloads, object locators, and free text.
- [ ] No helper returns raw PII or raw object/provider identifiers in safe summaries.
