# V2-048 Manifest Experiment Stale Schema Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the remaining V2-048 source-of-truth tables for salts, SDK manifests, disabled experiment scaffolding, rollups, and stale findings.
**Architecture:** A second expand-only migration keeps runtime MVP flag behavior separate from experiment analytics scaffolding. Experiment tables are available for contract and lint work, but production logging remains blocked by `feature_flags.experiment_logging_enabled = false`.
**Tech Stack:** Postgres 16.8, goose v3, sqlc, pgx v5, River jobs, Go 1.26.4.

---

## Source Inputs

- Primary spec: `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md`
- Required sections: MVP Scope Alignment, Data Model from `feature_flag_salt_manifest` through `feature_flag_stale_finding`, Deterministic Bucketing salt rules, Experiment Metric Integrity, Acceptance Criteria items 5, 10, 11, and 14
- Prior plan: `docs/plans/V2-048-feature-flags-kill-switches/V2-048-01-core-registry-schema.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202607020049_v2_048_feature_flags_manifests_experiments.sql`
- Create: `services/core/internal/db/queries/v2_048_feature_flags_manifests_experiments.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/queries_v2_048_manifests_test.go`
- Create: `services/core/internal/db/queries_v2_048_experiments_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Add `feature_flag_salt_manifest` with `(env, salt_version)` primary key, `public_salt_value`, exactly one active salt per env, state lifecycle, SDK etag, two-person prod approval fields, effective/retire windows, reason, and ticket.
- [ ] Add constraints that forbid active prod salt activation while prod experiment revisions use the old salt and require rollback evidence fields before `rolled_back`.
- [ ] Add `feature_flag_sdk_manifest` with env/surface, manifest version, salt version, config etag, V2-050 minimum app/API/runtime/update-channel fields, signed payload digest, and publication lifecycle.
- [ ] Add `feature_experiment_metric_contract` with conversion allowlist, attribution window, dedupe policies, inverse-probability sampling correction, internal/test/bot exclusion, guardrail fields, and product/Analytics/Privacy approvals.
- [ ] Add monthly partition roots for `feature_experiment_exposure_log` and `feature_experiment_conversion_log` with only hashed context, hashed bucketing key, hashed business object ref, bounded surface/event fields, and no raw identifiers.
- [ ] Add `feature_experiment_rollup` keyed by env, flag, revision, variant, date, and conversion event with sampled exposure, estimated exposure, conversion count, HLL estimate, sampling basis points, metric contract, rejected count, and guardrail status.
- [ ] Add `feature_flag_stale_finding` with finding type, severity, status, owner, opened/resolved timestamps, and extension metadata needed by stale-audit resolution.
- [ ] Add SQLC queries for salt lifecycle, SDK manifest publication/rollback, metric contract lookup, exposure/conversion insertion and dedupe lookup, rollup upsert, stale finding open/resolve/extend, and owner backlog queries.
- [ ] Extend `db:migration:check --spec V2-048` to fail when experiment tables permit raw phone, email, address, payment token, raw customer ID, raw actor ID, or free-form text columns.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-048
Push-Location services/core; go test ./internal/db -run "TestV2048Manifest|TestV2048Experiment|TestV2048Stale" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
```

Expected output:

- DB gate exits `0` and reports all manifest, experiment, rollup, and stale-finding tables present.
- Tests prove exactly one active salt per env, no unsafe experiment PII columns, rollup uniqueness, and stale finding status transitions.

## Acceptance Criteria

- [ ] Salt and SDK manifests are persisted authority, not environment variables or generated artifacts.
- [ ] Experiment scaffolding exists but does not enable production experiment logging.
- [ ] Exposure/conversion schemas contain hashes and bounded safe fields only.
- [ ] Stale findings can represent expired remove-by dates, ended experiments, overdue compliance reviews, owner missing, and no evaluation in 30 days.
