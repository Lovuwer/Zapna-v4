# V2-048 Registry Validation Seed Lint Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enforce flag keys, namespaces, lifecycle dates, core seeds, reserved downstream keys, and release-gate lint exactly as V2-048 defines.
**Architecture:** A small Go validation package powers API writes and seed validation, while Node gates inspect static registries and release manifests in CI. This keeps seed inventory and downstream surface manifests from drifting away from the Postgres/API contract.
**Tech Stack:** Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1, JSON Schema.

---

## Source Inputs

- Primary spec sections: Functional Requirements FR-002, FR-003, FR-004, Release Gate Manifest, Flag Inventory, Acceptance Criteria items 2 and 15
- Existing files: `specs/_feature_flag_registry.md`, `specs/_metric_alert_registry.md`, `scripts/repo/db-gate.ts`, `scripts/repo/production-readiness-evidence.ts`, `packages/release-manifest-schema`
- Prior plans: `V2-048-01-core-registry-schema.md`, `V2-048-02-manifest-experiment-stale-schema.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for registry fixture content.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/registry_validation.go`
- Create: `services/core/internal/featureflags/registry_validation_test.go`
- Create: `packages/release-manifest-schema/schemas/feature-flag-surface-manifest.schema.json`
- Create: `packages/release-manifest-schema/examples/feature-flag-surface-manifest.valid.json`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts`
- Modify: `specs/_feature_flag_registry.md`

## Tasks

- [ ] Implement key regex validation: `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, at least two dot-separated segments, every segment starting with lowercase letter.
- [ ] Encode the approved namespace allowlist: `feature_flags`, `platform.kill_switch`, `checkout`, `operator`, `operator_dashboard`, `customer`, `picker`, `rider`, `admin`, `compliance`, `restricted_sku`, `reorder_hints`, `ondc`, `wallet`, `subscriptions`, `surge_pricing`, `rider_tipping`, `tenant_data_export`, `phone_change`, `substitution_policy`, `multi_outlet`, and `experiment`.
- [ ] Implement lifecycle date validation: temporary rollout `remove_by <= created_at + 180 days`, emergency kill-switch review interval <= 30 days, permanent/compliance review interval <= 90 days, multivariate experiment requires `experiment_ends_at`.
- [ ] Seed the seven V2-048 core flags with these exact keys, defaults, risk/lifecycle classes, owners, dates, and fallback text from the spec: `feature_flags.remote_evaluation_enabled`, `feature_flags.admin_writes_enabled`, `feature_flags.experiment_logging_enabled`, `platform.kill_switch.checkout_create_order_enabled`, `platform.kill_switch.payment_capture_enabled`, `platform.kill_switch.order_fulfillment_mutations_enabled`, and `platform.kill_switch.provider_webhook_processing_enabled`.
- [ ] Register reserved downstream keys with default-before-owner behavior and no accidental activation for owner specs not yet shipped: `wallet.enabled`, `subscriptions.enabled`, `restricted_sku.enforcement_required`, `reorder_hints.enabled`, `ondc.channel_enabled`, `operator_dashboard.v2_enabled`, `surge_pricing.enabled`, `rider_tipping.enabled`, `tenant_data_export.enabled`, `phone_change.self_service_enabled`, `substitution_policy.enabled`, and `multi_outlet.routing_enabled`.
- [ ] Reject ordinary flag entries for sealed incident controls such as `withtenant_enforcement_enabled`.
- [ ] Add `feature-flag-surface-manifest.schema.json` for downstream release gates with required flag key, kill-switch key, owner, fallback, UI evidence, tests, metrics, dashboards, alerts, rollback steps, and `last_verified_at`.
- [ ] Extend `flag_registry_lint` behavior in the repo gates to fail on missing owner, invalid namespace, archived key usage, stale lifecycle date, missing fallback/test/metric/dashboard/alert/rollback evidence, or owner absent from service ownership registry.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestFlagKey|TestNamespace|TestLifecycle|TestSeedInventory" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-048
corepack pnpm gate-output:test -- packages/release-manifest-schema/schemas/feature-flag-surface-manifest.schema.json packages/release-manifest-schema/examples/feature-flag-surface-manifest.valid.json
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
```

Expected output:

- Go tests prove valid keys pass, invalid case/hyphen/single-segment keys fail, and lifecycle dates match V2-048.
- DB gate reports seed inventory and reserved downstream keys pass registry lint.
- JSON Schema fixture validates the downstream surface manifest shape.

## Acceptance Criteria

- [ ] Every core and reserved V2-048 flag key passes the final regex and namespace allowlist.
- [ ] Lifecycle classes enforce concrete `remove_by`, `review_by`, or `experiment_ends_at` dates.
- [ ] CI blocks missing new-surface flag, fallback, owner, test, observability, dashboard, alert, and rollback evidence.
- [ ] Sealed security invariants cannot be represented as ordinary feature flags.
