# V2-026 Step-Up Registry Schema Seed Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the canonical `auth_step_up_action` registry table and initial seed rows exactly as V2-026 defines them.
**Architecture:** The registry is migration-seeded, reviewed by security, and exported later into generated Go and TypeScript artifacts. Production mutation remains disabled because initial rows are `enabled = false`, `enforcement_mode = shadow`, and `registry_version = 1`.
**Tech Stack:** Postgres 16.8, SQL migrations, sqlc, Go 1.26.4, existing route metadata and DB gate tooling.

> **Post-baseline contract note (2026-08-03):** this plan records the immutable
> original seed and must not be edited into a rewrite of its applied migration.
> New canonical rows in `specs/_step_up_action_registry.md` for V2-024, V2-028,
> V2-057, V2-071, and V2-074 require one later additive V2-026 registry capsule and
> migration in the serialized V2-050 contract-integration wave. Until that
> reviewed migration, route metadata, generated guards, permission denials, and
> route-diff tests land, those protected routes remain fail-closed.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Data Model `auth_step_up_action`, Step-Up Action Registry, Proof policy semantics, Two-person policy semantics, Acceptance Criteria
- Existing registry: `specs/_step_up_action_registry.md`
- Existing capability registry: `specs/_capability_registry.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- Modify: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Create: `services/core/internal/authstepup/registry.go`
- Create: `services/core/internal/authstepup/registry_test.go`
- Create: `services/core/internal/authstepup/registry_store_test.go`
- Create: `services/core/internal/authstepup/registry_seed_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Create `auth_step_up_action` with `action_key`, `owner_spec_id`, `capability`, `allowed_actor_types`, `proof_policy`, `ttl_seconds`, `target_binding`, `two_person_policy`, `route_patterns`, `audit_event`, `enabled`, `enforcement_mode`, `registry_version`, nullable `disabled_at`, nullable `disabled_reason`, and nullable `disabled_by_actor_id`.
- [ ] Add checks for proof policies `customer_otp_device`, `customer_old_and_new_phone_device`, `staff_totp_or_webauthn`, `staff_strong_plus_two_person`, and `customer_or_staff_strong`.
- [ ] Add checks for target bindings `none`, `actor`, `tenant`, `resource`, and `case`.
- [ ] Add checks for two-person policies `not_required`, `required`, and `conditional_by_payload`.
- [ ] Add checks for enforcement modes `shadow`, `enforce`, and `disabled`.
- [ ] Add `ttl_seconds between 60 and 300`.
- [ ] Add query helpers to list rows, fetch row by `action_key`, fetch rows by route pattern, and read current `registry_version`.
- [ ] Seed exactly these active registry action keys: `account_delete`, `payment_method_remove`, `address_delete`, `phone_number_change_commit`, `support_recovery_risk_unlock`, `payout_config_change`, `platform_config_pricing_write`, `team_member_suspend`, `two_person_approve`, `risk_list_write`, `legal_hold_write`, `compliance_query_run`, `customer_data_export_download`, `session_logout_all`, `session_read_any`, `session_revoke_any`, `customer_data_export_on_behalf`, `tenant_data_export_download`, `csam_evidence_view`, `gstn_credential_update`, and `network_policy_change`.
- [ ] Seed each row with the owner, capability, actors, proof policy, TTL, target binding, two-person policy, and protected route pattern from the V2-026 table.
- [ ] Seed every row with `enabled = false`, `enforcement_mode = 'shadow'`, and `registry_version = 1`.
- [ ] Exclude `account_merge`, `dpdp_erasure_request`, `dpdp_export_request`, `dpdp_export_download`, `dpdp_dpo_approve`, and `dpdp_job_replay` from seed rows, generated metadata inputs, and route metadata.
- [ ] Add db gate checks that fail on missing rows, extra active rows, legacy PhonePe action naming, `account_merge`, missing route patterns, TTL outside range, non-shadow initial mode, or wrong registry version.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
Push-Location services/core; go test ./internal/authstepup ./internal/db -run "TestRegistry|TestRegistrySeed|TestProofPolicy|TestTwoPersonPolicy" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestRegistryStore -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate reports the initial registry rows match V2-026 exactly.
- Tests prove `account_merge` and blocked candidate actions are absent.
- Tests prove initial rows are route-diff-visible but cannot authorize production mutation.

## Acceptance Criteria

- [ ] `auth_step_up_action` is the canonical protected-action registry.
- [ ] Every initial row from the V2-026 table is present with exact metadata.
- [ ] Future/deferred action notes are absent from active registry rows.
- [ ] New challenges deny when `enabled = false`.
- [ ] Shadow rows cannot authorize a production high-risk mutation.
