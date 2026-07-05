# V2-052 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Split `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md` into small foundation slices that implement only the currently allowed non-destructive scope.
**Architecture:** V2-052 starts as expand-only Go/Postgres foundation work in `services/core`, reusing V2-004 tenant/idempotency/audit conventions and V2-026 protected-action proof contracts. Production TTL enforcement, physical deletion, purge, WORM/Object Lock claims, production legal-hold enforcement, live compliance exports, and approved-class promotion stay disabled until the named gates close.
**Tech Stack:** Go 1.26.4, Postgres 16.8, pgx v5, goose v3, Huma v2, chi v5, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, existing V2-004/V2-026/V2-050 repo gates.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Existing audit package: `services/core/internal/audit`
- Existing auth step-up package: `services/core/internal/authstepup`
- Existing V2-026 action registry: `specs/_step_up_action_registry.md`
- Existing capability registry: `specs/_capability_registry.md`
- Upstream foundations: `specs/V2-004-storefront-api-base-scaffold.md`, `specs/V2-026-auth-step-up-hardening.md`, and `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Parallel dependency in progress: `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md`
- Blocked downstream dependencies: V2-027, V2-029, V2-030, V2-051, V2-053, V2-061, and V2-023 production launch evidence

## Worktree And Memory Rules

- [ ] All implementation and review agents must work strictly in this worktree: `C:\Users\Joel\.config\superpowers\worktrees\Zapna v3\V2-052`.
- [ ] Agents must not use the dirty source checkout at `C:\Users\Joel\Documents\Zapna v3` for edits, commits, tests, or generated evidence.
- [ ] Agents must run `git status --short` in the V2-052 worktree before editing, before staging, and before handing off.
- [ ] Global Codex memories are disabled in `C:\Users\Joel\.codex\config.toml` with `features.memories = false`, `use_memories = false`, and `generate_memories = false`. Agents must use checked-in files, fresh command output, and user-provided instructions only.

## Mandatory Completion And Review Protocol

- [ ] Use `superpowers:using-git-worktrees` before executing any V2-052 implementation plan, and confirm the exact V2-052 worktree path above.
- [ ] Use `superpowers:test-driven-development` for every new behavior, helper, validator, endpoint, job, and gate.
- [ ] Use `superpowers:verification-before-completion` before claiming any V2-052 slice, command, gate, review, or acceptance criterion is complete.
- [ ] Use `superpowers:requesting-code-review` after each implementation slice and before moving to production-readiness review.
- [ ] Use `superpowers:systematic-debugging` before fixing any failed test, gate, or unexpected runtime behavior.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for every audit payload, redaction helper, decision record, legal-hold scope, log, metric, trace, fixture, support artifact, and export-related contract.
- [ ] Use `superpowers:zapna-with-tenant` for tenant-scoped Postgres reads, writes, background jobs, dry-run classifiers, legal-hold matches, and RLS tests.
- [ ] Use `superpowers:zapna-idempotency-pattern` for every mutating HTTP route, internal classify route, protected admin mutation, replay job, and idempotent workflow command.
- [ ] Record fresh verification evidence for every completed slice: exact command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If a required command cannot run, mark the slice `blocked` with the missing tool, service, env var, credential, approval, staging artifact, or reviewer verdict.
- [ ] Implementation agents cannot self-approve production readiness. Final readiness is evaluated only by `docs/plans/V2-052/V2-052-08-production-readiness-review.md`.

## Can-Do-Now Plan Set

| Status | Plan | Scope |
|---|---|---|
| PLANNED | `V2-052-01-audit-event-shape.md` | Define the V2-052 safe `audit_event` shape and append-only schema without WORM/Object Lock claims. |
| PLANNED | `V2-052-02-safe-audit-writer.md` | Implement the safe audit writer facade, fail-closed required writes, and no-raw-payload tests. |
| PLANNED | `V2-052-03-redaction-helpers.md` | Add reusable redaction helpers and synthetic India PII fixtures for audit, decisions, and legal holds. |
| PLANNED | `V2-052-04-retention-class-registry.md` | Add disabled/proposed retention class registry, approval record shell, table binding registry, and gate checks. |
| PLANNED | `V2-052-05-dry-run-retention-decisions.md` | Add immutable dry-run retention decision records, legal-calendar fixture tests, and no-op delete/purge behavior. |
| PLANNED | `V2-052-06-legal-hold-workflow-draft.md` | Add legal-hold schema and workflow draft behind disabled production flags with dry-run match decisions only. |
| PLANNED | `V2-052-07-protected-actions-fail-closed.md` | Wire V2-052 protected actions to V2-026 registry checks and fail closed when proofs or registry rows are missing. |
| BLOCKED_REVIEW | `V2-052-08-production-readiness-review.md` | Review the foundation implementation, but return `BLOCK_NOT_PRODUCTION_READY` until all GATE-052 approvals close. |

## Disabled Future Plan Set

These plans are intentionally disabled in this phase. They exist to prevent scope drift while V2-048 and other dependencies are being completed.

| Status | Plan | Blocker | Why disabled now |
|---|---|---|---|
| DISABLED | `V2-052-09-v2-048-production-flags-and-cohorts-disabled.md` | V2-048 plus GATE-052-011/012/013 | Production flags and cohorts must remain default-off until rollout evidence exists. |
| DISABLED | `V2-052-10-approved-class-promotion-disabled.md` | GATE-052-001/002/003/014 approvals | No retention class can move to `approved` in the can-do-now scope. |
| DISABLED | `V2-052-11-v2-051-event-emission-disabled.md` | V2-051 and GATE-052-007 | Events may be validate-only; production consumers cannot rely on V2-052 events. |
| DISABLED | `V2-052-12-v2-029-worm-object-lock-disabled.md` | V2-029 and GATE-052-004 | WORM, Object Lock, KMS, object legal holds, sealed downloads, and recovery claims are blocked. |
| DISABLED | `V2-052-13-active-retention-enforcement-disabled.md` | V2-027, V2-053, V2-061, V2-029, GATE-052-001/002/004/005/008/009/011/012/013 | Physical deletion, production purge, warm-row delete, and cold migration are out of scope. |
| DISABLED | `V2-052-14-export-erasure-admin-surfaces-disabled.md` | V2-027, V2-030, V2-053, V2-061, V2-026, GATE-052-006/008/009/010 | Production erasure/export/admin/support/compliance surfaces must expose blocked states only. |

## Execution Order

- [ ] Start with `V2-052-01-audit-event-shape.md`; every later slice needs the safe event columns and append-only invariant.
- [ ] Run `V2-052-02-safe-audit-writer.md` after plan 01 defines the durable event shape.
- [ ] Run `V2-052-03-redaction-helpers.md` before any decision, legal-hold, or protected-action payload builder is accepted.
- [ ] Run `V2-052-04-retention-class-registry.md` before dry-run classification or binding checks.
- [ ] Run `V2-052-05-dry-run-retention-decisions.md` after plans 03 and 04 define safe redaction and provisional registry behavior.
- [ ] Run `V2-052-06-legal-hold-workflow-draft.md` after retention decisions can record `blocked_by_legal_hold`.
- [ ] Run `V2-052-07-protected-actions-fail-closed.md` after V2-026 registry rows and protected-route guard seams are understood.
- [ ] Run `V2-052-08-production-readiness-review.md` only after implementation verification and independent slice reviews exist.
- [ ] Do not execute disabled plans 09 through 14 until their blockers are removed by accepted specs, approval records, and fresh evidence.

## Parallel Agent Split

- [ ] Agent A owns audit event shape and writer files: `services/core/internal/audit`, `services/core/migrations`, DB gate checks, and audit tests.
- [ ] Agent B owns redaction helpers and privacy fixtures: audit validators, redaction package files, synthetic PII tests, and fixture docs.
- [ ] Agent C owns retention registry and dry-run decisions: migrations, repository helpers, decision engine, legal-calendar tests, and dry-run job contracts.
- [ ] Agent D owns legal hold and protected actions: legal-hold schema, state machine, V2-026 registry checks, route denial tests, and idempotency tests.
- [ ] Agent E owns repo gates and reviewer evidence: `scripts/repo/db-gate.ts`, `scripts/repo/api-gate.ts`, `scripts/repo/production-readiness-*`, reviewer packet, and disabled-plan checks.
- [ ] Reviewer agents must be independent from implementation agents and receive only the spec excerpt, plan, diff, verification evidence, reviewer packet, and declared scope.

## Cross-Plan Rules

- [ ] Do not implement physical deletion, production purge, warm-row delete, cold migration, or destructive cleanup.
- [ ] Do not claim live WORM, Object Lock, KMS, IAM, backup, recovery, or sealed-download production readiness.
- [ ] Do not enable production legal-hold enforcement. Legal-hold workflow work is schema, state draft, dry-run matching, and disabled/fail-closed behavior only.
- [ ] Do not promote any retention class to `approved`; allowed statuses are `disabled`, `blocked_pending_approval`, and `proposed_pending_approval`.
- [ ] Do not build production compliance exports, cross-tenant query execution, customer export packages, tenant export packages, or broad support/admin read surfaces.
- [ ] Do not introduce Frappe, ERPNext, POSNext, ONDC, wallet, tipping, subscriptions, restricted SKUs, or legacy payment-provider naming.
- [ ] General audit rows must contain safe summaries, safe enum values, opaque IDs, hashes, reason codes, and retention metadata only.
- [ ] Raw object URLs, raw object keys, raw primary keys, phone numbers, emails, addresses, GPS, PAN, Aadhaar, OTPs, tokens, secrets, provider payloads, and free-text support notes are forbidden in audit, metrics, traces, fixtures, and reviewer evidence.
- [ ] Protected actions must fail closed when V2-026 registry evidence, target binding, fresh proof, two-person approval, idempotency, or audit write evidence is missing.
- [ ] Rollback for this phase means disabling default-off flags and leaving append-only audit, dry-run decisions, and legal-hold draft rows readable.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| Safe-field `audit_event`, append-only audit source of truth | `V2-052-01-audit-event-shape.md` |
| Safe audit writer, required-write failure behavior | `V2-052-02-safe-audit-writer.md` |
| Redaction helpers, unsafe field denial, synthetic PII fixtures | `V2-052-03-redaction-helpers.md` |
| Retention class registry, approval shell, table binding registry, disabled/proposed defaults | `V2-052-04-retention-class-registry.md` |
| Dry-run decisions, legal-calendar fixtures, no physical deletion, no production purge | `V2-052-05-dry-run-retention-decisions.md` |
| Legal-hold schema/workflow draft, disabled enforcement, replay decision recording | `V2-052-06-legal-hold-workflow-draft.md` |
| V2-026 protected actions, fail-closed admin routes, target-bound proof requirements | `V2-052-07-protected-actions-fail-closed.md` |
| Independent readiness decision and remaining GATE-052 blockers | `V2-052-08-production-readiness-review.md` |
| V2-048 flags and production cohort enablement | `V2-052-09-v2-048-production-flags-and-cohorts-disabled.md` |
| Approved class promotion and legal/finance/DPO approval records | `V2-052-10-approved-class-promotion-disabled.md` |
| V2-051 production event emission | `V2-052-11-v2-051-event-emission-disabled.md` |
| V2-029 WORM/Object Lock/KMS/object legal hold integration | `V2-052-12-v2-029-worm-object-lock-disabled.md` |
| Active enforcement, cold migration, physical deletion, purge | `V2-052-13-active-retention-enforcement-disabled.md` |
| V2-027/V2-053/V2-061/V2-030 production integrations and support surfaces | `V2-052-14-export-erasure-admin-surfaces-disabled.md` |

## Final Verification For V2-052 Plan Set

Run these after all enabled implementation slices are executed in a fully provisioned local environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./internal/audit ./internal/authstepup ./internal/retention -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-052
corepack pnpm api:lint --report json --spec V2-052
corepack pnpm api:generate --report json --spec V2-052
corepack pnpm api:check-drift --report json --spec V2-052
corepack pnpm repo:observability -- --spec V2-052 --report json
corepack pnpm repo:security -- --spec V2-052 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm production-readiness:pack -- --spec V2-052 --out docs/release/production-readiness/v2-052/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-052 --packet docs/release/production-readiness/v2-052/reviewer-packet.md --report json
```

Expected outcome:

- Enabled foundation commands exit `0` when their required local services are available.
- Commands needing Postgres, V2-026 registry evidence, V2-048 rollout evidence, V2-051 event schema evidence, V2-029 object evidence, staging dashboards, alerts, rollback drills, or approvals report exact blockers when unavailable.
- No physical deletion, purge, live WORM/Object Lock claim, production legal-hold enforcement, sealed artifact download, cross-tenant export, or approved-class promotion can pass under the can-do-now scope.
- Production readiness remains blocked until the independent review returns `APPROVE_PRODUCTION_READY` after GATE-052-001 through GATE-052-014 have approved evidence.

## Acceptance Criteria

- [ ] Every can-do-now requirement from the user is mapped to an enabled plan.
- [ ] Every disabled or future production behavior is listed as disabled in this index with a concrete blocker.
- [ ] Every plan requires useful superpowers skills, fresh verification evidence, and independent review discipline.
- [ ] Agents are instructed to work only in the V2-052 worktree and not use memories.
- [ ] The plan set never authorizes physical deletion, production purge, live WORM/Object Lock claims, or production legal-hold enforcement.
