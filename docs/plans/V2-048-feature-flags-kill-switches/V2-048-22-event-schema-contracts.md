# V2-048 Event Schema Contracts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Register and validate every V2-048 `feature_flag.*` and `feature_experiment.*` event payload with the V2-051 event schema registry.
**Architecture:** JSON fixtures define every event envelope and payload. Producer validation runs in tests and deployment gates, and deployment blocks if `flag_event_schema_lint` fails.
**Tech Stack:** JSON Schema, Node.js 22.16.0, Go producer fixtures, V2-051 event registry.

---

## Source Inputs

- Primary spec sections: Introduced Events, Background Jobs `flag_event_schema_lint`, Acceptance Criteria item 7, Contract Tests
- Prior plans: `V2-048-14-audit-events-safe-diff.md`, `V2-048-20-experiment-rollup-job.md`, `V2-048-21-stale-flag-audit.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `packages/api-contracts/fixtures/events/v2-048-feature-flag-events.valid.json`
- Create: `packages/api-contracts/fixtures/events/v2-048-feature-experiment-events.valid.json`
- Create: `services/core/internal/featureflags/event_schema_test.go`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts`

## Tasks

- [ ] Register schemas or fixtures for every listed flag event: `feature_flag.created.v1`, `feature_flag.revision_created.v1`, `feature_flag.approval_requested.v1`, `feature_flag.approval_decided.v1`, `feature_flag.activated.v1`, `feature_flag.paused.v1`, `feature_flag.archived.v1`, `feature_flag.rule_changed.v1`, `feature_flag.high_risk_changed.v1`, `feature_flag.emergency_disabled.v1`, `feature_flag.cache_invalidated.v1`, `feature_flag.status_read.v1`, `feature_flag.stale_detected.v1`, `feature_flag.stale_resolved.v1`, `feature_flag.sdk_parity_passed.v1`, and `feature_flag.sdk_manifest_published.v1`.
- [ ] Register schemas or fixtures for every listed experiment event: `feature_experiment.exposure_recorded.v1`, `feature_experiment.conversion_tagged.v1`, and `feature_experiment.rollup_completed.v1`.
- [ ] Register V2-051 schemas for permissions-matrix audit names if the event registry treats them as producer events; otherwise document them as V2-052 audit-record-only names with producer validation fixtures: `feature_flag.compliance_disable_denied` and `feature_flag.telemetry_read`.
- [ ] Validate common envelope fields and privacy class for each event.
- [ ] Reject payloads containing phone, email, exact address, exact GPS, payment token, raw customer ID, raw actor ID, raw bucketing key, or free-form customer/support text.
- [ ] Add producer validation tests that execute payload builders from each owning runtime/job slice.
- [ ] Extend `flag_event_schema_lint` in API/deployment gates to fail when a V2-048 producer emits an unregistered, incompatible, or privacy-unsafe payload.
- [ ] Record compatibility rule: optional fields may be added in `.v1`, removing/changing type requires a new event version.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run TestEventSchema -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Event schema tests validate every V2-048 event payload fixture.
- API gate fails on missing or incompatible event schemas.
- Security gate reports event fixtures contain no raw PII.

## Acceptance Criteria

- [ ] Every introduced event is registered, producer-validated, and covered by contract tests.
- [ ] Deployment blocks on event schema mismatch.
- [ ] Event payloads stay audit-safe and privacy-safe.
