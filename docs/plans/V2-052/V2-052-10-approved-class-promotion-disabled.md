# V2-052 Approved Class Promotion Disabled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Prevent retention classes from being promoted to `approved` until required legal, finance, privacy, security, SRE, and source-owner evidence exists.
**Architecture:** This is a disabled guardrail plan. The current V2-052 scope allows only disabled, blocked, or proposed classes.
**Tech Stack:** Postgres registry tables, production approval records, production-readiness gates.

---

## Status

`DISABLED`

## Blockers

- GATE-052-001 DPO/privacy approval for DPDP retention exceptions, erasure conflict behavior, minimization, and SLA.
- GATE-052-002 finance/legal/CA approval for financial, tax, payment, and legal-calendar basis.
- GATE-052-003 legal/compliance decision for PMLA/RBI KYC applicability.
- GATE-052-014 catalog image enrichment source/license/review/takedown/support-export/event/log/artifact inventory approval.

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before changing any approval behavior.
- [ ] Use `superpowers:requesting-code-review` for registry and approval workflow changes.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for approval evidence, class metadata, and safe audit events.
- [ ] Use `superpowers:zapna-idempotency-pattern` for approval mutations.

## Scope Guard

- [ ] Do not seed or migrate any V2-052 class to `approved`.
- [ ] Do not add class approval endpoints that can succeed in production.
- [ ] Do not treat markdown, fixture data, local command output, or support notes as production approval records.

## Activation Criteria

- [ ] Every required approval record is stored as a V2-052 `production_approval_record` with sealed evidence reference.
- [ ] Approval workflow has V2-026 protected-action proof, two-person approval, idempotency, and audit denial tests.
- [ ] Independent reviewers confirm the approval source of truth and evidence references.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-052
Push-Location services/core; go test ./internal/retention -run "TestRetentionClassApproval" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:production-ready -- --spec V2-052 --packet docs/release/production-readiness/v2-052/reviewer-packet.md --report json
```

Expected output:

- Gate output blocks approved-class promotion until approval records and reviewer evidence exist.

## Acceptance Criteria

- [ ] Can-do-now work cannot approve a retention class.
- [ ] Class promotion remains blocked without GATE-052 approval evidence.
