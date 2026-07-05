# V2-048 Release Gate Lint Surface Manifest Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement release-gate lint that blocks new major surfaces without a flag key, kill switch, fallback, owner, lifecycle date, tests, observability, and rollback evidence.
**Architecture:** Downstream specs provide machine-readable manifests validated by CI and production readiness gates. The lint cross-checks manifests with the feature flag registry, ownership registry, metric/alert registry, and archived/stale status.
**Tech Stack:** Node.js 22.16.0, TypeScript 5.8.3, JSON Schema, repo release gates.

---

## Source Inputs

- Primary spec sections: Dependencies Downstream Consumers, Release Gate Manifest, Functional Requirement FR-015, Rollout Plan item 12, Acceptance Criteria item 15
- Existing files: `scripts/repo/production-readiness-evidence.ts`, `scripts/repo/production-readiness-gate.ts`, `packages/release-manifest-schema`, `specs/_feature_flag_registry.md`, `specs/_metric_alert_registry.md`
- Prior plan: `V2-048-03-registry-validation-seed-lint.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for manifest fixtures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `scripts/repo/flag-registry-lint.ts`
- Create: `scripts/repo/flag-registry-lint.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `packages/release-manifest-schema/schemas/feature-flag-surface-manifest.schema.json`
- Create: `packages/release-manifest-schema/examples/feature-flag-surface-manifest.invalid.json`

## Tasks

- [ ] Validate required manifest fields exactly: spec ID, surface, flag key, kill-switch key, owner team/contact, lifecycle class, remove/review date, fallback behavior, fallback UI evidence, tests, metrics, dashboards, alerts, rollback steps, and last verified timestamp.
- [ ] Fail when flag key regex or namespace is invalid.
- [ ] Fail when manifest points to an archived flag or stale finding blocks owner promotion.
- [ ] Fail when fallback/test/metric/dashboard/alert/rollback evidence is missing.
- [ ] Fail when remove/review dates are stale or lifecycle class does not match the owning flag.
- [ ] Fail when owner team is absent from service ownership registry available to release process.
- [ ] Fail when a new major customer, operator, owner, admin, payment, provider, privacy, compliance, or mobile surface lacks the manifest.
- [ ] Require downstream V2-010, V2-013, V2-015, and V2-016 consuming-app evidence proving no direct component fetch bypasses the generated flag client before production enablement.
- [ ] Add production-readiness packet evidence for release-gate lint output.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/flag-registry-lint.test.mjs
corepack pnpm repo:production-ready -- --spec V2-048 --packet docs/release/production-readiness/v2-048/reviewer-packet.md --report json
corepack pnpm repo:release-dry-run -- --spec V2-048 --candidate v2-048-staging-candidate-001 --env staging --report json
```

Expected output:

- Lint tests prove valid manifest passes and every missing/invalid field named above fails.
- Production-readiness and release dry-run gates include V2-048 flag registry lint evidence or block with explicit packet prerequisite.

## Acceptance Criteria

- [ ] New major surfaces cannot ship without V2-048 flag/kill-switch/release evidence.
- [ ] Registry lint is machine-readable and included in readiness packets.
- [ ] Archived or stale flags cannot be used for new production enablement.
