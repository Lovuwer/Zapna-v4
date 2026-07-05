# V2-048 Rule Context Validation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement deterministic rule predicate validation, evaluation context validation, and canonical context hashing.
**Architecture:** A focused `featureflags` package parses rule JSON into typed clauses before storage and compiles evaluation contexts into safe canonical structures. Unknown runtime clauses evaluate false, while admin writes reject invalid or forbidden clauses before revisions can activate.
**Tech Stack:** Go 1.26.4, standard `crypto/sha256`, V2-050 semver helpers.

---

## Source Inputs

- Primary spec sections: Rule Predicate Schema, Evaluation Context Schema, Functional Requirements FR-001, FR-006, FR-008, FR-009, Security and Privacy, Unit Tests
- Existing files: `services/core/internal/apiversioning/semver.go`, `services/core/internal/api/problem.go`
- Prior plans: `V2-048-03-registry-validation-seed-lint.md`, `V2-048-05-deterministic-bucketing-parity.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/context.go`
- Create: `services/core/internal/featureflags/context_test.go`
- Create: `services/core/internal/featureflags/rules.go`
- Create: `services/core/internal/featureflags/rules_test.go`
- Create: `services/core/internal/featureflags/privacy_test.go`
- Modify: `services/core/internal/featureflags/registry_validation.go`

## Tasks

- [ ] Define `EvaluationContext` fields exactly from the spec and reject phone, email, address, exact GPS, payment token, raw identity document, and free-form text fields with `flag.context_invalid`.
- [ ] Implement canonical context hashing using sorted JSON keys after removing nulls and fields outside the schema.
- [ ] Implement typed clause validation and runtime evaluation for `tenant_id in`, `outlet_id in`, `customer_id in`, `actor_type in`, `customer_segment in`, `geo_state in`, `surface in`, `device_os in`, `app_version semver_gte`, `native_build_number gte`, `runtime_version eq`, `update_channel in`, `api_version gte`, `date_time_window`, and `traffic percentage`.
- [ ] Enforce `traffic` basis points from 0 to 100000 and `bucket_by` limited to `customer_id`, `tenant_id`, `outlet_id`, `actor_id`, or `anonymous_bucket_id`.
- [ ] Allow empty `all` only when the rule is the last priority rule.
- [ ] Reject compliance-critical rules containing traffic, customer targeting, customer segment, anonymous bucket ID, or multivariate values.
- [ ] Make unknown field/op/value type or missing context evaluate `false` at runtime and emit a fallback reason for metrics.
- [ ] Require server callers to provide tenant/object scope derived from auth/session/object lookup; client-provided tenant/object context is client-safe only and cannot authorize server-only flags.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestContext|TestRule|TestPrivacy" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Rule tests cover every allowed clause and rejection case.
- Context tests prove canonical hash stability and null/unknown-field removal.
- Security gate reports no raw PII accepted in V2-048 context fixtures.

## Acceptance Criteria

- [ ] Rule predicate schema v1 is implemented exactly.
- [ ] Evaluation context schema is implemented exactly.
- [ ] Unknown clauses fail closed without panics.
- [ ] Compliance-critical targeting restrictions are enforced before activation.
