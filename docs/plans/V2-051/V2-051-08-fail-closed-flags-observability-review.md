# V2-051 Fail Closed Flags Observability Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add fail-closed V2-048 flag references, operational evidence, runbooks, and independent production-readiness review scaffolding for the default-off V2-051 foundation.
**Architecture:** Observability gates verify low-cardinality metrics, safe logs, dashboard and alert definitions, disabled runtime state, rollback behavior, and blocker reporting. Independent reviewers decide only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
**Tech Stack:** Prometheus/OpenTelemetry, Node.js gate tooling, production-readiness packet scripts, Markdown runbooks.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Observability, Audit Events, Rollout Plan, Rollback, BLOCKED DECISION `BD-051-001`, BLOCKED DECISION `BD-051-002`
- Existing registries: `specs/_feature_flag_registry.md`, `specs/_metric_alert_registry.md`
- Existing readiness tooling: `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.
- [ ] Use `codex-security:security-diff-scan` before final readiness review.

## Owned Files And Directories

- Create: `ops/runbooks/v2-051-events-outbox.md`
- Create: `infra/observability/v2-051-events-outbox.md`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Create: `docs/release/production-readiness/v2-051/evidence/verification-commands.json`
- Create: `docs/release/production-readiness/v2-051/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-051/reviews/v2-051-security-privacy-review.md`
- Create: `docs/release/production-readiness/v2-051/reviews/v2-051-sre-release-review.md`
- Create: `docs/release/production-readiness/v2-051/reviews/v2-051-backend-platform-review.md`
- Create: `docs/release/production-readiness/v2-051/reviews/v2-051-production-readiness-lead-review.md`

## Tasks

- [ ] Add fail-closed flag evidence.
  - Reference `events.outbox.dispatcher.enabled`, `events.outbox.replay.enabled`, `events.outbox.publisher_validation_mode`, `events.schema.enforce_pii_gate`, `events.schema.dual_publish.enabled`, `events.catalog.generation.enabled`, and `events.retention.archiver.enabled`.
  - Prove missing V2-048 evaluator disables dispatcher, replay, dual publish, catalog generation, and retention archiver.
  - Prove publisher validation cannot downgrade to warning/bypass without explicit incident/security evidence.

- [ ] Add runbook.
  - Include registry snapshot mismatch triage.
  - Include publish rejection triage.
  - Include DLQ reason triage.
  - Include disabled dispatcher and disabled replay expected behavior while V2-048 is incomplete.
  - Include rollback steps: set dispatcher disabled, replay disabled, keep rows durable, drain leases or let them expire, reconcile by tenant/event/consumer/partition.
  - Include warning that support and owner roles cannot view raw payloads.

- [ ] Add observability definitions and gate checks.
  - Include required V2-051 metrics with allowed labels only.
  - Fail forbidden labels: tenant id, event id, aggregate id, customer id, phone, email, and raw exception text.
  - Include dashboard panels for queue depth, dispatch lag, partition lag, delivery outcomes, DLQ count by reason, replay outcomes, schema versions by state, registry snapshot hash, publish rejections, and disabled runtime state.
  - Include alerts for registry mismatch, critical event DLQ, dispatch lag, partition lag, PII policy violations, catalog generation failure, non-critical DLQ aging, and archive checksum failure.

- [ ] Extend production-readiness packet.
  - Include spec path, plan paths, current commit, git status, diff summary, touched files, verification commands, generated registry hashes, DB gate output, observability output, disabled flag evidence, and known blockers.
  - Include explicit blocker rows for `BD-051-001`, V2-048 runtime flags, V2-052 retention/purge approval, and absent staging dispatcher/replay activation evidence.

- [ ] Add independent reviewer templates.
  - Security/privacy review checks PII policy, raw payload absence, RLS, audit safety, replay authorization, and support redaction.
  - SRE/release review checks disabled runtime behavior, metrics, alerts, rollback, snapshot mismatch readiness, and durable row preservation.
  - Backend platform review checks schema registry, publisher helper, outbox/DLQ/replay table invariants, idempotency, and generated drift gates.
  - Production-readiness lead review aggregates reviewer verdicts and blocks conditional approvals.

## Verification Commands

```powershell
corepack pnpm repo:observability -- --spec V2-051 --report json
node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs
corepack pnpm production-readiness:pack -- --spec V2-051 --out docs/release/production-readiness/v2-051/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-051 --packet docs/release/production-readiness/v2-051/reviewer-packet.md --report json
```

Expected output:

- Observability gate exits `0` when required definitions and disabled-runtime evidence exist.
- Packet command exits `0` and records blockers explicitly.
- Production-ready gate returns `BLOCK_NOT_PRODUCTION_READY` until `BD-051-001`, V2-048, V2-052, staging activation evidence, and independent approvals exist.

## Acceptance Criteria

- [ ] V2-051 operational runbook exists.
- [ ] Observability gate covers metrics, labels, alerts, dashboards, and disabled state.
- [ ] Reviewer packet names all blockers instead of hiding them.
- [ ] Independent reviewers cannot conditionally approve production readiness.
