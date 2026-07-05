# V2-048 Experiment Metric Contract Gates Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement experiment metric-contract validation and launch gates while keeping experiment logging disabled for V2-048 MVP production.
**Architecture:** Metric contracts are persisted and validated so future experiments can use deterministic assignment safely. Production launch and logging remain blocked unless `feature_flags.experiment_logging_enabled` is intentionally enabled by later accepted scope.
**Tech Stack:** Go 1.26.4, pgx v5, Postgres 16.8.

---

## Source Inputs

- Primary spec sections: MVP Scope Alignment, Data Model `feature_experiment_metric_contract`, Functional Requirements FR-016, Experiment Metric Integrity, Acceptance Criteria item 14
- Prior plans: `V2-048-02-manifest-experiment-stale-schema.md`, `V2-048-09-admin-create-revision-api.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/experiment_contract.go`
- Create: `services/core/internal/featureflags/experiment_contract_test.go`
- Modify: `services/core/internal/featureflags/admin_create_handlers.go`
- Modify: `services/core/internal/featureflags/admin_create_handlers_test.go`

## Tasks

- [ ] Validate non-empty allowed conversion event names and require the primary conversion event to appear in the allowlist.
- [ ] Enforce attribution window 1 to 720 hours and exposure dedupe window default 24 hours.
- [ ] Enforce conversion dedupe policies `first_per_context_per_event`, `one_per_order_or_business_id`, and `all_unique_conversion_ids`.
- [ ] Require inverse-probability sampled exposure correction when sampling basis points are below 100000.
- [ ] Require `exclude_internal_traffic = true`, `exclude_test_tenants = true`, and a bot filter policy in prod.
- [ ] Require privacy review status approved, legal basis, consent or opt-out handling, allowed conversion events, attribution window, dedupe policy, sampling policy, internal/test exclusion, guardrail metric, rollback threshold, and dashboard formula metadata before launch.
- [ ] Deny production exposure/conversion logging while `feature_flags.experiment_logging_enabled` is false.
- [ ] Ensure experiment assignment remains deterministic even when logging is disabled.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestExperimentContract|TestExperimentLaunchGate" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Tests prove missing metric contract, expired privacy review, missing legal basis, missing opt-out policy, missing event allowlist, missing guardrail, and disabled experiment logging all block launch/logging.
- Security gate reports no experiment fixture stores raw PII.

## Acceptance Criteria

- [ ] A/B launches are blocked until metric contract, privacy, legal, opt-out, event allowlist, guardrail, and dashboard requirements exist.
- [ ] Experiment logging remains disabled by default for MVP.
- [ ] Assignment can work without analytics being business authority.
