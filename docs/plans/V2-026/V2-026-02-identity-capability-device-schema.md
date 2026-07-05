# V2-026 Identity Capability Device Schema Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the V2-026 actor identity, capability, and device posture tables with SQLC access and RLS-safe tests.
**Architecture:** An expand-only migration creates the local auth source-of-truth tables. SQLC queries and Go store tests enforce no raw Kratos identifiers, exact capability grants, device posture denial states, and tenant/case isolation.
**Tech Stack:** Postgres 16.8, goose-style SQL migrations, sqlc, pgx v5, Go 1.26.4, existing V2-004 tenant context helpers.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Data Model `auth_actor_identity`, `auth_actor_capability`, `auth_device_binding`; Security and Privacy; Testing Plan integration tests
- Existing migration baseline: `services/core/migrations/202606280001_v2_004_base_tables.sql`
- Existing SQLC config: `services/core/sqlc.yaml`
- Existing tenant tests: `services/core/internal/db/tenant_context_test.go`, `services/core/internal/db/rls_integration_test.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- Create: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/authstepup/store.go`
- Create: `services/core/internal/authstepup/store_test.go`
- Create: `services/core/internal/authstepup/store_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Create `auth_actor_identity` with `actor_id`, `kratos_identity_id_hash`, `actor_type`, `status`, `created_at`, and `updated_at`.
- [ ] Add checks for actor type values `customer`, `tenant_member`, `platform_member`, `service`.
- [ ] Add checks for status values `active`, `disabled`, `risk_locked`, `pending_review`.
- [ ] Add unique index on `kratos_identity_id_hash`.
- [ ] Create `auth_actor_capability` with `actor_id`, nullable `tenant_id`, `capability`, `source`, `status`, nullable `case_id`, `granted_at`, nullable `expires_at`, and nullable `revoked_at`.
- [ ] Add unique active grant constraint for `(actor_id, tenant_id, capability, case_id)` where `status = 'active'`.
- [ ] Create `auth_device_binding` with `id`, `actor_id`, `client_surface`, nullable `binding_secret_hash`, nullable `public_key_thumbprint`, `attestation_status`, `app_version`, `runtime_version`, `status`, nullable `last_seen_ip_hash`, and nullable `last_seen_at`.
- [ ] Add checks for client surfaces `customer_app`, `customer_web`, `operator_web`, `admin_web`, `picker_app`, and `rider_app`.
- [ ] Add checks for device statuses `active`, `rotated`, `lost`, `revoked`, and `risk_locked`.
- [ ] Enable and force RLS on tenant-scoped capability rows and device views that include tenant context.
- [ ] Add SQLC queries for actor lookup by Kratos identity hash, active capability list, exact capability check, case capability check, active device lookup, and device status update.
- [ ] Add db gate checks for all V2-026 table names, no raw Kratos identity/session columns, no raw phone columns, and no raw token columns.
- [ ] Add integration tests proving cross-tenant capability reads are denied without the approved platform case path.
- [ ] Add integration tests proving `status <> 'active'` actor and risky device states deny challenge creation and token consume helpers.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
Push-Location services/core; go test ./internal/authstepup ./internal/db ./internal/authz -run "TestStore|TestActor|TestCapability|TestDevice|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestStoreIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate reports V2-026 identity, capability, and device tables present with safe columns only.
- SQLC-generated code compiles.
- RLS integration tests pass or block with an explicit missing `ZAPNA_TEST_DATABASE_URL` or database service reason.

## Acceptance Criteria

- [ ] `auth_actor_identity`, `auth_actor_capability`, and `auth_device_binding` match the spec fields and enum values.
- [ ] Raw Kratos identity IDs and raw Kratos session IDs are not stored.
- [ ] Role/display names do not authorize protected actions.
- [ ] High-risk step-up denies failed, lost, revoked, and risk-locked devices.
- [ ] Tenant and platform support reads use RLS-safe paths and case/capability checks.
