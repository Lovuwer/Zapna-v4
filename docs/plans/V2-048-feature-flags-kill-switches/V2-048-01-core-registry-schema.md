# V2-048 Core Registry Schema Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the Postgres source-of-truth tables for flag definitions, immutable revisions, rule rows, approvals, and evaluation logs.
**Architecture:** An expand-only migration creates enum-like constraints, indexes, monthly partition roots, and SQLC queries without enabling runtime flag behavior. Validation stays duplicated at database and service boundaries so seed data, API writes, and migrations are held to the same contract.
**Tech Stack:** Postgres 16.8, goose v3, sqlc, pgx v5, Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md`
- Required sections: Domain Invariants, Source of Truth and Write Paths, Data Model through `feature_flag_evaluation_log`, NFR evaluation log partitioning, Acceptance Criteria item 1
- Existing files: `services/core/migrations`, `services/core/internal/db/queries`, `services/core/sqlc.yaml`, `scripts/repo/db-gate.ts`, and `scripts/repo/db-gate.test.mjs`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202607020048_v2_048_feature_flags_core.sql`
- Create: `services/core/internal/db/queries/v2_048_feature_flags_core.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/queries_v2_048_core_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Add `feature_flag` with unique `(env, key)`, final key regex, lifecycle/risk/client-exposure constraints, owner/fallback fields, default JSON, status, `remove_by`, `review_by`, `experiment_ends_at`, and timestamps.
- [ ] Enforce emergency kill-switch constraints: lifecycle `emergency_kill_switch`, risk `emergency_kill_switch`, boolean type, platform scope, server-safe defaults, and `fail_closed = true`.
- [ ] Enforce compliance-critical constraints: boolean type, platform scope, `client_exposure = server_only`, `fail_closed = true`, no percentage/multivariate targeting path.
- [ ] Add `feature_flag_revision` with monotonic `revision_no`, append-only states, active partial unique index, copied default value, `rules_digest`, `variant_schema_json`, `salt_version`, `sampling_rate_basis_points` constrained from 0 to 100000 with default 5000, experiment privacy/legal/opt-out fields, approver, activation timestamp, and reason.
- [ ] Add `feature_flag_rule` with unique priority per revision, predicate/value JSON, active draft flag, revision-priority index, and optional admin-search GIN index only.
- [ ] Add `feature_flag_approval` with action, requester, approver, status, risk, incident/ticket fields, expiry windows, and approver-differs-from-requester constraints where expressible.
- [ ] Add monthly partition root for `feature_flag_evaluation_log` with hashed context and bucketing keys only, evaluation source enum values, partition key, and 90-day raw retention comment/evidence metadata.
- [ ] Add SQLC queries to create/read flags, create/list revisions, create/list rules, create/list approvals, fetch active revision, append evaluation log, and detect active revision uniqueness conflicts.
- [ ] Extend `db:migration:check --spec V2-048` to fail when any core table, index, constraint, partition root, privacy restriction, or SQLC query coverage is absent.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-048
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
Push-Location services/core; go test ./internal/db -run TestV2048Core -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate exits `0` and reports V2-048 core registry tables, constraints, indexes, partitions, and no raw PII columns in evaluation logs.
- Go DB tests prove active revision uniqueness, lifecycle constraint failures, emergency/compliance constraint failures, and approval requester/approver separation.

## Acceptance Criteria

- [ ] Core source-of-truth tables match the V2-048 data model fields and constraints.
- [ ] Active behavior cannot exist without an immutable active revision.
- [ ] Active revisions cannot be mutated in place by schema or query design.
- [ ] Evaluation logs store hashes and safe dimensions only.
- [ ] DB gate blocks a missing or weakened core registry schema.
