# V2-048 Permissions Step-Up Compliance Policy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enforce the V2-048 permissions matrix, fresh step-up requirements, tenant spoof prevention, and compliance-invariant denial rules.
**Architecture:** A dedicated policy layer wraps V2-026 authorizer and step-up checks so API handlers can request one named action decision. Negative tests are first-class and cover every explicitly denied actor and invariant.
**Tech Stack:** Go 1.26.4, V2-026 authstepup, V2-004 RLS/tenant context.

---

## Source Inputs

- Primary spec sections: Permissions Matrix, Security and Privacy, Domain Invariants, Functional Requirements FR-008, FR-011, FR-012, Permission and Security Tests
- Existing files: `services/core/internal/authz`, `services/core/internal/authstepup`, `services/core/internal/db/tenant_context.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/permissions.go`
- Create: `services/core/internal/featureflags/permissions_test.go`
- Create: `services/core/internal/featureflags/compliance_policy.go`
- Create: `services/core/internal/featureflags/compliance_policy_test.go`
- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authstepup/authorizer.go` only if V2-048 capabilities need registration.

## Tasks

- [ ] Register capability constants `feature_flags.read`, `feature_flags.status.read`, `feature_flags.telemetry.read`, `feature_flags.write`, `feature_flags.activate`, `feature_flags.archive`, `feature_flags.approve`, and `feature_flags.emergency_disable`.
- [ ] Implement action policy for client-safe evaluate, server-only evaluate, create draft flag, activate prod revision, launch experiment revision, high-risk change, emergency safe-off, support status lookup, telemetry read, stale finding resolution, and SDK parity release.
- [ ] Require fresh step-up for prod/high-risk create, approval decision, activation, emergency disable, telemetry tenant filters, and high-risk flag changes.
- [ ] Deny anonymous clients, tenant owners, operators, customers, and support from writing or listing flag definitions.
- [ ] Prevent cross-tenant context spoof by requiring server-derived tenant/object scope for server-only evaluations.
- [ ] Return `flag.compliance_policy_violation` for compliance-critical traffic, multivariate, customer targeting, client exposure, or fail-open attempts.
- [ ] Return `flag.compliance_disable_forbidden` and emit `feature_flag.compliance_disable_denied` audit evidence for ordinary API attempts to disable or weaken RLS, tenant isolation, audit logging, DPDP obligations, two-person approval, or legally required restricted-SKU enforcement; if V2-051 requires versioned producer schemas for permissions-matrix audit records, register `feature_flag.compliance_disable_denied.v1` in the event schema slice before production.
- [ ] Add tests for every row in the permissions matrix, including missing capability, requester self-approval, missing Security approver, opted-out experiment no-logging, support redaction, and SDK parity release bypass denial.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/authz ./internal/authstepup -run "TestFeatureFlagPermission|TestCompliancePolicy" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Permission tests prove every allowed and explicitly denied actor/action from the matrix.
- Security gate reports compliance invariant denial checks are present.

## Acceptance Criteria

- [ ] Every admin and telemetry action is capability-backed.
- [ ] Fresh step-up is enforced for prod and high-risk decisions.
- [ ] Compliance-critical constraints cannot be bypassed through normal flag APIs.
- [ ] Tenant spoofing does not change server-only evaluation.
