# V2-048 Admin Read Create Revision API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement protected admin APIs for listing, reading, diffing, creating draft flag definitions, and creating draft revisions with idempotency, expected base revision, validation, safe diffs, and audit linkage.
**Architecture:** Read handlers return redacted registry and revision metadata for `feature_flags.read`. Mutating handlers use the V2-004 idempotency store and V2-026 capability/step-up boundary; successful writes persist state, audit event, idempotency record, and invalidation intent in one transaction before responding.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, V2-004 idempotency, V2-026 authstepup.

---

## Source Inputs

- Primary spec sections: Admin APIs list/read/diff/create flag/create revision, Source of Truth and Write Paths, Functional Requirements FR-010, FR-011, API examples, Permissions Matrix
- Prior plans: `V2-048-01-core-registry-schema.md`, `V2-048-04-rule-context-validation.md`, `V2-048-14-audit-events-safe-diff.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/admin_create_handlers.go`
- Create: `services/core/internal/featureflags/admin_create_handlers_test.go`
- Create: `services/core/internal/featureflags/admin_read_handlers.go`
- Create: `services/core/internal/featureflags/admin_read_handlers_test.go`
- Create: `services/core/internal/featureflags/admin_store.go`
- Create: `services/core/internal/featureflags/admin_store_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-create-flag.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-create-revision.valid.json`

## Tasks

- [ ] Register `GET /v1/admin/feature-flags` requiring `feature_flags.read`, pagination, env/status/surface filters, and redacted summary fields only.
- [ ] Register `GET /v1/admin/feature-flags/{key}` requiring `feature_flags.read` and returning definition, active revision metadata, lifecycle dates, fallback behavior, owner, approvals, stale finding summary, and no raw server-only predicates unless the actor has admin read scope.
- [ ] Register `GET /v1/admin/feature-flags/{key}/diff` requiring `feature_flags.read` and returning safe env/revision diffs using the safe diff digests from the audit plan.
- [ ] Register `POST /v1/admin/feature-flags` requiring `Idempotency-Key`, `feature_flags.write`, reason text, owner fields, fallback behavior, and lifecycle date fields.
- [ ] Require fresh step-up for prod platform-scope draft creation and return stable problem codes for missing capability, missing idempotency key, missing reason, invalid lifecycle date, or invalid namespace.
- [ ] Register `POST /v1/admin/feature-flags/{key}/revisions` requiring `Idempotency-Key`, base revision, salt version, rules, reason, and expected validation from rule/context/bucketing plans.
- [ ] Validate `default_value_json`, `value_json`, and `variant_schema_json` against flag type; multivariate weights must sum exactly to 100000.
- [ ] Require experiment metric contract fields, privacy review, legal basis, opt-out policy, allowed conversion events, and internal/test exclusion before creating a production experiment revision.
- [ ] Store request hash and response in V2-004 idempotency records; replay matching key/hash with `idempotency_replayed = true` and reject key reuse with different hash as `409 idempotency.key_reuse`.
- [ ] Generate safe diff digests without raw sensitive values or long free-form text.
- [ ] Emit pending audit event payloads for `feature_flag.created.v1`, `feature_flag.revision_created.v1`, and `feature_flag.rule_changed.v1`.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/idempotency ./internal/httpserver -run "TestAdminRead|TestAdminDiff|TestAdminCreate|TestAdminRevision|TestIdempotency" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm api:check-drift --report json --spec V2-048
```

Expected output:

- Handler tests prove read capability denial, redacted list/read/diff output, idempotency replay, key reuse conflict, safe diff redaction, flag type validation, and experiment gate denial.
- API gates report create flag/revision request and response fixtures are valid.

## Acceptance Criteria

- [ ] Admin create APIs enforce idempotency, reason capture, capability checks, validation, audit, and safe diffs.
- [ ] Admin list/read/diff APIs expose operational metadata without leaking raw server-only predicates to unauthorized readers.
- [ ] No active behavior is created by draft flag or draft revision writes alone.
- [ ] Experiment revision creation cannot bypass privacy and metric-contract requirements.
