# V2-004 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Run an independent production-readiness review for the completed V2-004 Storefront API base scaffold.
**Architecture:** Implementation agents provide verification evidence; independent reviewers evaluate security, SRE, client platform, commerce platform, rollback, observability, and release evidence without modifying code or docs; the final gate returns only an approved or blocked verdict.
**Tech Stack:** V2-004 reviewer packet, gate-output JSON, production-readiness scripts, Git diff evidence, staging smoke artifacts, dashboard and alert exports.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`
- Plan set: `docs/plans/V2-004/`
- Implementation evidence: `docs/release/production-readiness/v2-004/evidence/`
- Reviewer packet: `docs/release/production-readiness/v2-004/reviewer-packet.md`

## Mandatory Reviewer Rules

- [ ] Reviewers must be independent from the agents that implemented the slice they review.
- [ ] Reviewers must not modify code or docs during review.
- [ ] Reviewers only decide whether the result is production ready for the declared V2-004 scope.
- [ ] Allowed verdicts are `APPROVE_PRODUCTION_READY` and `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Conditional approval is `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Local-only success, partial progress, missing staging proof, missing rollback proof, or unverifiable command output is not production ready.

## Owned Files And Directories

- Create: `docs/release/production-readiness/v2-004/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-004/reviews/v2-004-security-privacy-review.md`
- Create: `docs/release/production-readiness/v2-004/reviews/v2-004-sre-release-review.md`
- Create: `docs/release/production-readiness/v2-004/reviews/v2-004-client-platform-review.md`
- Create: `docs/release/production-readiness/v2-004/reviews/v2-004-commerce-platform-review.md`
- Create: `docs/release/production-readiness/v2-004/reviews/v2-004-production-readiness-lead-review.md`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`

## Reviewer Packet Requirements

- [ ] Include the V2-004 spec path and commit SHA.
- [ ] Include all plan paths under `docs/plans/V2-004/`.
- [ ] Include the implementation diff summary and touched file list.
- [ ] Include exact verification commands, exit codes, pass/fail summaries, and artifact paths.
- [ ] Include Go compile/test evidence for `services/core`.
- [ ] Include DB/RLS evidence for forced RLS, no `BYPASSRLS`, tenant context, no pooled leak, and cross-tenant denial.
- [ ] Include OpenAPI/client evidence for metadata lint, generated-client drift, compatibility, TypeScript compile, and hardcoded URL gate.
- [ ] Include idempotency, audit, hidden-object, pagination, rate-limit, webhook, and worker test evidence.
- [ ] Include observability dashboard exports, alert rule exports, alert drill records, smoke artifacts, and runbook path.
- [ ] Include rollback drill evidence proving evidence tables were preserved.

## Review Tasks

- [ ] Run the Security and Privacy review.
  - Verify RLS enabled/forced on tenant-scoped tables.
  - Verify no request/admin handler uses `BYPASSRLS`.
  - Verify tenant context uses transaction-local `SET LOCAL`.
  - Verify object-level authorization and hidden-object denial behavior.
  - Verify audit rows exist for required allow, deny, replay, webhook, job, admin, support, and rate-limit events.
  - Verify logs, traces, problem responses, generated examples, audit safe diffs, and metrics exclude raw PII/secrets.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [ ] Run the SRE release review.
  - Verify `/health`, `/readiness`, internal `/metrics`, `/v1/version`, and `/v1/openapi.json` behavior.
  - Verify readiness fails on dependency, migration, audit sink, Redis/rate-limit, worker, or policy-version mismatch.
  - Verify dashboards, alerts, alert fixtures, runbook, staging smoke, and rollback drill evidence.
  - Verify OpenAPI public listener negative test returns no schema bytes.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [ ] Run the Client Platform review.
  - Verify Go-emitted OpenAPI 3.1 includes required metadata and stable operation IDs.
  - Verify generated TypeScript client compiles without hand patches.
  - Verify UI surfaces use `@zapna/api-client-ts` and do not handwrite Storefront API route strings or response types.
  - Verify generated-client publication hold and last-passing-package rollback evidence.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [ ] Run the Commerce Platform review.
  - Verify route records include method, path, schemas, example, auth class, tenant source, object predicate, capability, idempotency scope, rate-limit policy, audit event, error codes, pagination metadata when required, and generated-client tag.
  - Verify idempotency replay, in-progress, key reuse, and unknown side-effect behavior.
  - Verify provider webhook receipt, tenant unresolved, duplicate, dead-letter, and dispatch behavior.
  - Verify worker tenant derivation and one-tenant transaction behavior.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [ ] Run the production-readiness lead review.
  - Confirm all reviewer verdicts are present and approved.
  - Confirm no slice is marked blocked or missing verification.
  - Confirm production rollout starts with no business routes beyond base endpoints.
  - Confirm rollback disables failed route registration and generated-client publication while preserving evidence.
  - Output the final verdict.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-004 --out docs/release/production-readiness/v2-004/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-004 --packet docs/release/production-readiness/v2-004/reviewer-packet.md --report json
```

Expected output:

- The packet command exits `0` and writes `docs/release/production-readiness/v2-004/reviewer-packet.md`.
- The production-readiness gate exits `0` only when all required independent reviewer verdicts are `APPROVE_PRODUCTION_READY`.
- Any missing command output, missing artifact path, missing reviewer file, conditional approval, staging-only gap, or rollback evidence gap exits non-zero with `BLOCK_NOT_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] Independent Security, SRE, Client Platform, Commerce Platform, and production-readiness lead reviews exist.
- [ ] Every review uses only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
- [ ] The final gate blocks unless all V2-004 evidence and reviewer approvals are present.
- [ ] Production readiness is not self-approved by implementation agents.

