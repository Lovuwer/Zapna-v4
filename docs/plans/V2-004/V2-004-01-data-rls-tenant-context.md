# V2-004 Data RLS Tenant Context Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create the durable Storefront API base tables, forced RLS policies, tenant transaction helper, and database verification gates required by V2-004.
**Architecture:** Goose migrations define the base tables and forced tenant policies; Go database helpers enter tenant context with transaction-local `SET LOCAL`; gates and integration tests prove RLS isolation and prevent `BYPASSRLS` request pools.
**Tech Stack:** Go 1.26.4, pgx v5, goose v3, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`
- Required spec sections: Data Model, RLS Baseline, Tenant Context Rules, Testing Plan, Acceptance Criteria, Rollout Plan item 1 and item 4
- Existing service scaffold: `services/core`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If Postgres is unavailable for integration tests, mark this slice `blocked` with the missing `ZAPNA_TEST_DATABASE_URL` or service startup blocker.
- [ ] Hand this slice to the independent production-readiness review in `V2-004-07-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202606280001_v2_004_base_tables.sql`
- Create: `services/core/internal/db/pool.go`
- Create: `services/core/internal/db/tenant_context.go`
- Create: `services/core/internal/db/tenant_context_test.go`
- Create: `services/core/internal/db/rls_integration_test.go`
- Create: `services/core/internal/db/queries/v2_004_base.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `scripts/repo/db-gate.ts`
- Create: `scripts/repo/db-gate.test.mjs`
- Modify: `package.json`

## Tasks

- [ ] Add the expand-only V2-004 base migration.
  - Create `idempotency_record` with required fields, primary key `(tenant_id, scope, key)`, state check for `in_progress`, `completed`, `failed_retryable`, and `failed_terminal`, `expires_at` index, and partial resource uniqueness on `(tenant_id, scope, resource_type, resource_id)` when resource columns are present.
  - Create `api_webhook_receipt` with required provider, event id, raw body hash, signature status, provider account ref, nullable resolved tenant id, object refs, state, error code, and timestamps.
  - Create `api_audit_log` with required request, actor, capability, action, target, decision, reason, idempotency, safe JSONB, hashed client context, retention class, and timestamp fields.
  - Create `api_rate_limit_policy` with `policy_key`, `policy_version`, `route_pattern`, `method`, `bucket_key_template`, `limit`, `window_seconds`, `burst`, `scope`, `owner`, and timestamps.
  - Enable and force RLS on all tenant-scoped base tables.
  - Add tenant policies using `tenant_id = current_setting('app.tenant_id', true)::uuid` for reads and writes.
  - Seed base rate-limit policies for `/v1/openapi.json`, public reads, customer reads, customer mutations, operator reads, operator mutations, admin reads, admin high-risk mutations, provider webhooks, and system worker commands.

- [ ] Add SQL query files and sqlc wiring.
  - Add query methods for idempotency insert, replay lookup, completed response update, mismatch audit lookup, webhook receipt insert, webhook state update, unresolved webhook selection, audit insert, rate policy list, and rate policy version lookup.
  - Update `services/core/sqlc.yaml` so generated code includes `services/core/internal/db/queries/v2_004_base.sql`.
  - Keep query inputs typed as UUID/text/jsonb/timestamptz rather than string-concatenated SQL.

- [ ] Add the tenant transaction helper.
  - Implement a helper that begins a transaction and executes `SET LOCAL app.tenant_id`, `SET LOCAL app.request_id`, and `SET LOCAL app.actor_id` inside the transaction before tenant-scoped queries run.
  - Reject empty tenant id, request id, or actor id before starting tenant work.
  - Use `SET LOCAL` only; do not set tenant context at session scope.
  - Expose a platform-global helper only for sentinel tenant id `00000000-0000-0000-0000-000000000000` and only when the caller supplies an audited platform action name.

- [ ] Add unit tests for tenant context.
  - Assert the helper emits `SET LOCAL` statements before invoking tenant-scoped work.
  - Assert missing tenant id returns `tenant.required` classification.
  - Assert ambiguous tenant input returns `tenant.context_ambiguous` classification.
  - Assert the helper rolls back when the callback returns an error.

- [ ] Add real Postgres RLS integration tests.
  - Create fixture rows for tenant A and tenant B.
  - Assert selecting tenant rows without `app.tenant_id` is denied.
  - Assert tenant A cannot read or update tenant B rows even when application-side filtering is intentionally permissive.
  - Assert tenant context set in one transaction does not leak into the next pooled transaction.
  - Assert standard tenant RLS is enabled and forced for `idempotency_record` and `api_audit_log`.
  - Assert `api_webhook_receipt` access is controlled through server-owned receipt state queries because verified unresolved rows have `resolved_tenant_id = NULL`.
  - Assert `api_rate_limit_policy` is protected by readiness/version gates and capability-scoped admin access; add tenant RLS only for future tenant override rows that include `tenant_id UUID NOT NULL`.

- [ ] Add the database gate.
  - Implement `scripts/repo/db-gate.ts` behind `corepack pnpm db:migration:check --report json`.
  - Fail when a tenant-scoped table lacks `tenant_id UUID NOT NULL`.
  - Fail when a tenant-scoped table lacks both `ENABLE ROW LEVEL SECURITY` and `FORCE ROW LEVEL SECURITY` in migrations.
  - Fail when a request/admin database DSN or role name contains `BYPASSRLS` or an approved bypass marker is missing a platform aggregate function justification.
  - Emit gate-output JSON compatible with `packages/release-manifest-schema/schemas/gate-output.schema.json`.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json
Push-Location services/core; go test ./internal/db -run TestTenantContext -count=1; Pop-Location
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/db -run TestRLS -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
```

Expected output:

- `db:migration:check` exits `0` and reports every tenant-scoped V2-004 base table as RLS-enabled and RLS-forced.
- The gate reports `api_webhook_receipt` and `api_rate_limit_policy` as V2-004 controlled tables with their spec-defined access model instead of forcing them into the standard tenant-table policy.
- Tenant context unit tests pass without a database service.
- RLS integration tests pass against real Postgres and fail closed when tenant context is missing.
- Full Go tests pass.

## Acceptance Criteria

- [ ] `idempotency_record`, `api_webhook_receipt`, `api_audit_log`, and `api_rate_limit_policy` exist with the fields and constraints required by the spec.
- [ ] Every tenant-scoped base table has `tenant_id UUID NOT NULL`, RLS enabled, and RLS forced.
- [ ] `api_webhook_receipt` supports verified unresolved receipts with `resolved_tenant_id = NULL` and controlled support/SRE queries.
- [ ] `api_rate_limit_policy` is governed by policy-version readiness checks and capability-scoped admin access, with tenant RLS reserved for tenant override rows that include `tenant_id`.
- [ ] Tenant-scoped database access uses transaction-local `SET LOCAL` for `app.tenant_id`, `app.request_id`, and `app.actor_id`.
- [ ] No request/admin handler pool uses a `BYPASSRLS` role.
- [ ] Real Postgres tests prove no-context denial, cross-tenant denial, and no pooled tenant-context leak.
- [ ] The migration and RLS gate emits schema-valid JSON evidence.
