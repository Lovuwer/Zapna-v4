# V2-048 Audit Events Safe Diff Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Emit safe audit events and safe JSON diff digests for all V2-048 state changes without leaking PII or sensitive free-form values.
**Architecture:** Feature flag services build event payloads through a typed producer layer. The producer redacts raw values, hashes actor/context identifiers, and persists audit alongside state changes before invalidation or response success.
**Tech Stack:** Go 1.26.4, V2-052 audit writer, V2-051 event schema registry, SHA256.

---

## Source Inputs

- Primary spec sections: Source of Truth and Write Paths, Admin API safe JSON diffs, Introduced Events, Security and Privacy, Observability Logs, Failure Modes audit write fails
- Existing files: `services/core/internal/audit/audit.go`, `services/core/internal/audit/postgres_writer.go`
- Prior plans: `V2-048-09-admin-create-revision-api.md`, `V2-048-10-approval-activation-pause-archive-api.md`, `V2-048-11-emergency-disable-api.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for audit/idempotency transaction ordering checks.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/audit_events.go`
- Create: `services/core/internal/featureflags/audit_events_test.go`
- Create: `services/core/internal/featureflags/safe_diff.go`
- Create: `services/core/internal/featureflags/safe_diff_test.go`
- Modify: `services/core/internal/audit/audit.go`
- Modify: `services/core/internal/audit/audit_test.go`

## Tasks

- [ ] Implement common event envelope fields: event ID, event name, schema version, producer, occurred time, env, request ID, actor hash, optional service actor, idempotency scope/ref hash, lawful tenant ID, and `privacy_class = audit_safe`.
- [ ] Implement payload builders for every `feature_flag.*` event except cache invalidation and stale audit events owned by later slices.
- [ ] Implement audit-record builders for permissions-matrix audit names `feature_flag.compliance_disable_denied` and `feature_flag.telemetry_read`, with the same no-PII and hashed-identifier rules as versioned producer events.
- [ ] Implement payload builders for `feature_experiment.*` events used by disabled experiment scaffolding without enabling production logging.
- [ ] Redact or digest `created_reason`, `decision_reason`, `rollout_note`, rule bodies, defaults, target values, previous values, and long free-form strings before audit.
- [ ] Reject event payloads containing phone, email, exact address, exact GPS, payment token, raw customer ID, raw actor ID, raw bucketing key, or free-form customer/support text.
- [ ] Ensure audit write failure aborts admin mutation before activation and allows idempotent retry after audit recovery.
- [ ] Record `bucketing_impact` when variant names, weights, or bucket key source change.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/audit -run "TestFeatureFlagAudit|TestSafeDiff|TestAuditFailure" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Audit tests prove required fields, safe digests, no raw PII, audit failure transaction abort, and bucketing-impact detection.
- Security gate reports no unsafe audit fixture content.

## Acceptance Criteria

- [ ] Every state-changing write emits an audit-safe event in the same transaction.
- [ ] Safe diffs are useful for review and do not expose sensitive values.
- [ ] Audit write failure prevents activation.
