# V2-050 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Run an independent production-readiness review for the completed V2-050 API versioning, deprecation lifecycle, generated-client, mobile long-tail, EAS rollout, observability, and rollback scope.
**Architecture:** Implementation agents provide fresh verification evidence; independent reviewers evaluate security/privacy, SRE/release, API contract/client, mobile platform, support/admin operations, rollback, observability, and release evidence without modifying code or docs. The final gate returns only approved or blocked.
**Tech Stack:** V2-050 reviewer packet, gate-output JSON, production-readiness scripts, Git diff evidence, staging smoke artifacts, dashboard and alert exports, EAS rollout evidence, mobile release evidence.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Plan set: `docs/plans/V2-050/V2-050-00-plan-index.md` through `docs/plans/V2-050/V2-050-07-observability-telemetry-sunset-gates.md`
- Implementation evidence: `docs/release/production-readiness/v2-050/evidence/`
- Reviewer packet: `docs/release/production-readiness/v2-050/reviewer-packet.md`
- Existing readiness tooling: `scripts/repo/production-readiness-pack.ts` and `scripts/repo/production-readiness-gate.ts`

## Mandatory Reviewer Rules

- [x] Reviewers must be independent from the agents that implemented the slice they review.
- [x] Reviewers must not modify code or docs during review.
- [x] Reviewers only decide whether the result is production ready for the declared V2-050 scope.
- [x] Allowed verdicts are `APPROVE_PRODUCTION_READY` and `BLOCK_NOT_PRODUCTION_READY`.
- [x] Conditional approval is `BLOCK_NOT_PRODUCTION_READY`.
- [x] Local-only success, partial progress, missing staging proof, missing EAS proof, missing rollback proof, report-only gate gaps, or unverifiable command output is not production ready.

## Owned Files And Directories

- Create: `docs/release/production-readiness/v2-050/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-050/evidence/verification-commands.json`
- Create: `docs/release/production-readiness/v2-050/evidence/staging-smoke.v2-050-staging-candidate-001.json`
- Create: `docs/release/production-readiness/v2-050/evidence/rollback-drill.v2-050-staging-candidate-001.json`
- Create: `docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json`
- Create: `docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json`
- Create: `docs/release/production-readiness/v2-050/reviews/v2-050-security-privacy-review.md`
- Create: `docs/release/production-readiness/v2-050/reviews/v2-050-sre-release-review.md`
- Create: `docs/release/production-readiness/v2-050/reviews/v2-050-api-contract-client-review.md`
- Create: `docs/release/production-readiness/v2-050/reviews/v2-050-mobile-platform-review.md`
- Create: `docs/release/production-readiness/v2-050/reviews/v2-050-support-admin-review.md`
- Create: `docs/release/production-readiness/v2-050/reviews/v2-050-production-readiness-lead-review.md`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`

## Reviewer Packet Requirements

- [x] Include V2-050 spec path and commit SHA.
- [x] Include all V2-050 plan paths under `docs/plans/V2-004/`.
- [x] Include current `git status --short` output and block when unrelated dirty files make review evidence ambiguous.
- [x] Include implementation diff summary and touched file list.
- [x] Include `docs/release/production-readiness/v2-050/evidence/verification-commands.json` with exact verification commands, exit codes, pass/fail summaries, started/ended timestamps, and artifact paths.
- [x] Include acceptance checklist status, known blockers, waiver state, rollback state, and owner-resolution status.
- [x] Include DB evidence for namespace registry, route version constraints, mobile policy tables, compatibility aggregates, EAS rollout evidence, and emergency exceptions.
- [x] Include route runtime evidence for registered external routes, required headers, deprecation headers, sunset 410 before handler execution, internal API version mismatch, and sanitized meta routes.
- [x] Include OpenAPI/client evidence for Go backend compile, V2-050 OpenAPI artifact drift, breaking-change gate, API-change trailer gate, generated-client drift, old-client fixtures, and UI hardcoded usage gate.
- [x] Include mobile compatibility evidence for version-policy decisions, protected-route 426/503/410 behavior, support-route allowlist, support-window calculations, web build skew, and public privacy tests.
- [x] Include Expo/EAS evidence for profiles, runtimeVersion policy, channels, remote app version source, production auto-increment, staging runtime smoke, rollout decision persistence, monitor thresholds, and rollback decisions.
- [x] Include admin/audit/support evidence for capabilities, step-up controls, idempotency, expected version, audit fail-closed behavior, blocked-client support static response, support runbook, and aggregate telemetry privacy.
- [x] Include observability evidence for metrics, logs, traces, dashboards, alerts, sunset gate formulas, compatibility aggregate privacy thresholds, staging smoke, and rollback drills.
- [x] Include owner sign-offs required before CI gates move from warning to blocking mode.
- [x] Include `docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json` and `docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json`.

## Review Tasks

- [x] Run the Security and Privacy review.
  - Verify public version-policy and blocked-client support responses do not reveal tenant existence, account status, store status, user role, order data, install existence, device identifiers, or PII.
  - Verify compatibility telemetry is aggregated before persistence and raw install-level stream TTL is at most 24 hours.
  - Verify dashboard and support cells below 50 distinct installs are suppressed.
  - Verify restricted gate evaluators persist rounded counts and pass/fail evidence, never install IDs.
  - Verify admin writes require fresh step-up and immutable audit.
  - Verify generated clients do not log request/response bodies by default.
  - Verify force-upgrade responses use coarse reason codes only.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [x] Run the SRE release review.
  - Verify compatibility decision service availability target, fail-open/fail-closed behavior, and cache rules.
  - Verify route registry mismatch is zero in CI and startup.
  - Verify required metrics, traces, logs, dashboards, and alerts exist.
  - Verify version-policy p95 latency evidence and public route inventory latency evidence.
  - Verify deprecation header audit, route registry reconcile, mobile aggregate, deadline enforcer, and EAS rollout monitor jobs.
  - Verify staging smoke and rollback drills exist.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [x] Run the API Contract and Client review.
  - Verify every external route uses the registered `/v{major}` namespace convention or an allowed exception.
  - Verify forbidden aliases are absent outside registered deprecated compatibility aliases.
  - Verify OpenAPI enum modes, change classification, API-change trailers, breaking-change gate, and old-client compatibility fixtures.
  - Verify `@zapna/api-client-ts` is generated from Go-emitted OpenAPI and UI imports typecheck.
  - Verify generated client surfaces deprecation headers, route-sunset responses, 426 upgrade decisions, idempotency replay, and schema-version metadata.
  - Verify generated-client rollback evidence.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [x] Run the Mobile Platform review.
  - Verify customer, picker, and rider apps send mobile headers after bootstrap.
  - Verify version-policy fetches occur on cold start, login completion, foreground resume after 12 hours, and before protected deep links.
  - Verify policy decisions gate protected API calls.
  - Verify soft, deadline, force, runtime, API-client, and kill-switch decisions map to the required V2-041 message keys.
  - Verify Expo profiles, runtimeVersion policy, channels, native-build rules, staging runtime proof, production rollout evidence, and old-client support windows.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [x] Run the Support and Admin Operations review.
  - Verify admin namespace, route, mobile policy, compatibility, and EAS rollout endpoints require the exact capabilities and controls from the permissions matrix.
  - Verify idempotency, expected version, reason, audit, and fail-closed behavior for mutations.
  - Verify support runbook instructs support to collect only app/platform/version/channel/request/support fields and never asks for identifiers or tokens.
  - Verify support cannot override compatibility decisions.
  - Verify emergency support notes are persisted and surfaced to support/admin UI.
  - Output only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

- [x] Run the production-readiness lead review.
  - Confirm every reviewer verdict is present and approved.
  - Confirm no implementation slice is marked blocked or missing verification.
  - Confirm warning-mode CI promotion criteria have API platform owner and release owner sign-off.
  - Confirm production rollout remains gated until zero blocking-class warnings for five consecutive business days, generated-client diff clean, old-client fixtures passing, and non-blocking flaky warning rate below 1 percent.
  - Confirm first production deprecation uses a non-critical admin/meta route and completes the 180-day sunset evidence path before any commerce route is sunset.
  - Confirm rollback preserves registry, audit, compatibility telemetry, EAS rollout decisions, and generated-client evidence.
  - Output the final verdict.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-050 --out docs/release/production-readiness/v2-050/reviewer-packet.md
corepack pnpm repo:release-dry-run -- --spec V2-050 --candidate v2-050-staging-candidate-001 --env staging --report json
corepack pnpm repo:production-ready -- --spec V2-050 --packet docs/release/production-readiness/v2-050/reviewer-packet.md --report json
```

Expected output:

- The packet command exits `0` and writes `docs/release/production-readiness/v2-050/reviewer-packet.md`.
- The release dry-run exits `0` and writes `docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json` plus `docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json`.
- The production-readiness gate exits `0` only when all required independent reviewer verdicts are `APPROVE_PRODUCTION_READY`.
- Any missing command output, missing artifact path, missing reviewer file, conditional approval, report-only gap, staging-only gap, EAS evidence gap, mobile device-lab gap, owner approval gap, or rollback evidence gap exits non-zero with `BLOCK_NOT_PRODUCTION_READY`.

## Acceptance Criteria

- [x] Independent Security/Privacy, SRE/Release, API Contract/Client, Mobile Platform, Support/Admin, and production-readiness lead reviews exist.
- [x] Every review uses only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
- [x] Production readiness is not self-approved by implementation agents.
- [x] The final gate blocks unless all V2-050 evidence, owner approvals, rollback drills, and reviewer approvals are present.
- [x] Production enablement remains gated until the spec acceptance criteria, telemetry gates, rollback drills, and release-owner approvals pass.
