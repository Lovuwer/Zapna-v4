# V2-033 Observability Privacy Rollback And Evidence Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 19 for telemetry privacy, operational failure behavior, rollback credibility, and readiness-gate completeness.

**Architecture:** Terra and Luna `xhigh` reviewers inspect runtime telemetry, runbooks, trusted staging artifacts, and negative readiness tests read-only. Repairs remain with the Plan 19 owner.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), observability/security/readiness gates, launch smoke evidence.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: Plans 00/19, observability/runbook/readiness diff, all prior slice reviews, gate reports, staging drill, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/19-operations/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/19-operations/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/19-operations/verification-commands.json`

## Tasks

- [ ] Confirm external pilot, upstream, role, and rollback evidence is accepted
  only through the detached signed manifest and protected-environment trust
  root defined by Plan 00/19; repository-authored trust flags and dummy hashes
  must fail.
- [ ] Confirm observability, security, and forbidden-scope artifacts are bound
  by exact ledger digests, and that final approval requires the separate
  detached signed independent-review attestation.

- [ ] Run read-only Terra `xhigh` review for metrics/cardinality, privacy boundaries, alert/runbook ownership, enablement/rollback ordering, and readiness dependency logic.
- [ ] Run independent Luna `xhigh` reviews split across telemetry/privacy and rollback/readiness-verifier behavior.
- [ ] Search logs, metrics, traces, audit, fixtures, examples, runbooks, packets, and reports for raw rows/headers/product text, PII, object keys, signed URLs, paths, formulas, secrets, or high-cardinality identifiers.
- [ ] Confirm rollback evidence uses trusted staging state, blocks new/partial handoff, preserves immutable evidence and current V2-024/order reads, and has an exact recovery check.
- [ ] Mutation-test readiness fixtures so every missing required slice verdict, pilot/V2-029/RLS/worker/XLSX/API/privacy/rollback artifact and every conditional/self verdict blocks.
- [ ] Route findings through separate Terra adjudication, Plan 19 owner TDD repair, fresh gates/drill, and fresh Terra/Luna review. Repeated verifier/privacy failures become explicit allowlists and CI invariants.
- [ ] Record dual verdicts. Missing real pilot or staging evidence may still allow `APPROVE_SLICE_SCOPE` when the slice correctly blocks readiness, but production must remain blocked.

## Verification

```powershell
corepack pnpm repo:observability -- --spec V2-033 --report json
corepack pnpm repo:security -- --spec V2-033 --report json
corepack pnpm repo:production-ready:test
corepack pnpm production-readiness:pack -- --spec V2-033 --out docs/release/production-readiness/v2-033/reviewer-packet.md
```

## Acceptance Criteria

- [ ] No unresolved telemetry, privacy, rollback, alert, runbook, readiness, or verifier finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 21; production remains blocked until every full-scope artifact exists.
