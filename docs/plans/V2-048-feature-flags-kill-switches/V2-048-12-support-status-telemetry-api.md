# V2-048 Support Status Telemetry API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement support-safe flag status and aggregate telemetry read APIs without exposing raw rules, contexts, actor IDs, or tenant-wide private data.
**Architecture:** Read handlers enforce capabilities and case/ticket references before returning redacted operational summaries. Telemetry remains aggregate by default; tenant-level filters require fresh step-up and V2-052 case-bound rules.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, V2-026 capabilities, V2-052 audit retention classes.

---

## Source Inputs

- Primary spec sections: Admin APIs status and telemetry, Support Status Lookup, Permissions Matrix, Security and Privacy, Observability Logs
- Prior plans: `V2-048-01-core-registry-schema.md`, `V2-048-13-permissions-step-up-compliance-policy.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/support_handlers.go`
- Create: `services/core/internal/featureflags/support_handlers_test.go`
- Create: `services/core/internal/featureflags/telemetry_read.go`
- Create: `services/core/internal/featureflags/telemetry_read_test.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Create: `packages/api-contracts/fixtures/v2-048-support-status.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-telemetry-query.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-telemetry-query-errors.valid.json`

## Tasks

- [ ] Register `GET /v1/admin/feature-flags/{key}/status` requiring `feature_flags.status.read` and case/ticket reference.
- [ ] Return only flag key, env, status, current value summary, fallback behavior, last changed time, optional incident ID, and support message code.
- [ ] Deny support mutation, rule diff, raw telemetry, raw evaluation context, raw actor IDs, tenant-wide browsing, and missing ticket references.
- [ ] Register `GET /v1/admin/feature-flags/{key}/evaluations` requiring `feature_flags.telemetry.read`.
- [ ] Support `from`, `to`, `variant`, `conversion_event_name`, and optional `tenant_id` only with step-up and case/incident-bound authorization.
- [ ] Return aggregate telemetry unless the requester has an active incident/case-bound approval; never return phone, email, address, exact GPS, payment data, raw customer ID, raw actor ID, raw bucketing key, or free-form text.
- [ ] Emit `feature_flag.status_read.v1` and `feature_flag.telemetry_read` audit evidence with hashed case and reader IDs; if V2-051 requires versioned producer schemas for permissions-matrix audit records, register `feature_flag.telemetry_read.v1` in the event schema slice before production.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestSupportStatus|TestTelemetryRead" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Tests prove redacted status, missing ticket denial, mutation denial, aggregate telemetry, tenant-filter step-up requirement, and no raw PII in responses.
- Security gate reports support and telemetry fixtures are safe.

## Acceptance Criteria

- [ ] Support can explain disabled behavior without seeing rules or raw context.
- [ ] Telemetry reads are aggregate by default and case-bound for sensitive filters.
- [ ] Status lookup emits audit evidence.
