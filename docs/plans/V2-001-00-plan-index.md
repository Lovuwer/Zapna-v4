# V2-001 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn `specs/V2-001-repo-infrastructure-phase-0-scaffold.md` into a sequence of small implementation plans that can be assigned to parallel agents without overlapping ownership.
**Architecture:** V2-001 is split into repo/workspace foundation, Go/OpenAPI/client generation, CI/security/branch protection, and Expo/release evidence. Each downstream plan owns a narrow file set and must emit machine-readable verification evidence.
**Tech Stack:** Go 1.26.x, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Huma v2, chi v5, Redocly CLI 1.34.5, openapi-typescript 7.8.0, Expo SDK 56 stable train, GitHub Actions, Gitleaks, OSV Scanner, Syft, Grype, Cosign.

---

## Source Inputs

- Primary spec: `specs/V2-001-repo-infrastructure-phase-0-scaffold.md`
- Implementation order: `specs/_implementation_order.md`
- OSS decisions: `specs/_oss_repository_research_addendum_2026-06-27.md`
- Release baseline: `specs/_release_engineering_baseline.md`
- EAS baseline: `specs/_eas_mobile_release_baseline.md`
- Test evidence baseline: `specs/_test_evidence_baseline.md`

## Mandatory Completion And Review Protocol

- [ ] Every implementation agent must use `superpowers:verification-before-completion` before claiming any task, slice, gate, or plan is complete.
- [ ] Completion evidence must include the exact command run, exit code, relevant pass/fail counts, artifact paths, and the line-by-line checklist result for the plan acceptance criteria.
- [ ] An agent report without fresh verification output is not completion evidence.
- [ ] If a required command cannot run, the slice status is `blocked`, not complete.
- [ ] After implementation agents finish their own verification, run `docs/plans/V2-001-05-production-readiness-review.md`.
- [ ] Independent reviewers must not modify code or docs during review. They only decide whether the result is production ready for the V2-001 scope.
- [ ] Reviewer outcomes are only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`. Conditional approvals are treated as blocks.
- [ ] The only reviewer requirement is production readiness. Effort, partial progress, good intent, and "works locally except..." do not count.

## Execution Order

- [ ] Finish `docs/plans/V2-001-01-workspace-toolchain.md` first. It creates root paths, pins, package discovery, and the first `repo:layout` / `repo:toolchain` gates.
- [ ] Start `docs/plans/V2-001-02-go-openapi-client.md` after root workspace and `services/core` path exist.
- [ ] Start `docs/plans/V2-001-03-ci-security-branch-protection.md` after the root scripts and package manager commands exist.
- [ ] Start `docs/plans/V2-001-04-expo-release-evidence.md` after app workspace paths exist; production store submission remains blocked by BD-001.
- [ ] Run `docs/plans/V2-001-05-production-readiness-review.md` after all slice verification evidence is attached.
- [ ] Promote gates from report-only to blocking only after one full CI run, false-positive triage, and Platform/SRE/Security/Release sign-off.

## Parallel Agent Split

- [ ] Agent A owns workspace and toolchain files only: root manifests, `pnpm-workspace.yaml`, `.node-version`, `.go-version`, `CODEOWNERS`, baseline directories, and `repo:layout` / `repo:toolchain`.
- [ ] Agent B owns Go API contract files only: `services/core`, `packages/api-contracts`, `packages/api-client-ts`, and API drift commands.
- [ ] Agent C owns CI and security files only: `.github/workflows/repo-baseline.yml`, `.github/rulesets/`, `security/`, `tools/gate-runner/`, and `tools/affected-change-matrix/`.
- [ ] Agent D owns Expo and release evidence only: `apps/customer-app`, `apps/picker-app`, `apps/rider-app`, `.github/workflows/mobile-release.yml`, release schemas, waiver runbooks, and observability release evidence.
- [ ] Reviewer agents are independent from implementation agents. They receive only the reviewer packet, the relevant plan, the spec excerpt, diffs, and verification evidence.

## Cross-Agent Rules

- [ ] Do not include Frappe/POSNext scaffold in V2-001. Current V2 direction is BYO ERP, and native ERPNext/Frappe/POSNext paths are paused future scope.
- [ ] Use Razorpay naming only in downstream payment-related references. V2-001 should not introduce legacy payment-provider naming or payment provider runtime behavior.
- [ ] Do not implement product workflows, catalog, checkout, inventory, payment, auth, notification, or tenant domain APIs in V2-001.
- [ ] Keep generated artifacts checked in only where V2-001 explicitly requires them, especially OpenAPI snapshots and TypeScript client output.
- [ ] Every gate wrapper must emit the common gate-output JSON shape before exit.
- [ ] Prefer report-only gates during initial rollout; blocking mode requires evidence and owner approval.

## Final Verification For V2-001 Plan Set

Run these after implementation plans are executed:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
corepack pnpm repo:layout --report json
corepack pnpm repo:toolchain --report json
corepack pnpm api:lint --report json
corepack pnpm api:generate --report json
corepack pnpm api:check-drift --report json
corepack pnpm repo:security --report json
corepack pnpm repo:expo --report json
corepack pnpm repo:release-dry-run --report json
corepack pnpm production-readiness:pack -- --spec V2-001 --out docs/release/production-readiness/v2-001/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-001 --packet docs/release/production-readiness/v2-001/reviewer-packet.md --report json
```

Expected outcome:

- Each command exits `0` for a compliant fixture workspace or emits a schema-valid report-only failure with owner/action.
- No V2-001 production store submission is marked unblocked until BD-001 is resolved.
- No domain product behavior is introduced by the foundational repo work.
