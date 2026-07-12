# V2-033 Current-Source SQL Contract Verifier Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `zapna-slice-review-verdict` and `requesting-code-review`. All reviewers are read-only.

**Goal:** Independently determine whether Plan 02A provides trustworthy, maintainable, bounded current-source exhaustive SQL-contract evidence without changing the production contract.

**Architecture:** Three independent reviewers inspect the Plan 02A diff and run fresh checks from its head. Terra owns source authority and evidence fidelity. One GPT-5.6 Luna reviewer owns module boundaries, concurrency, timeout, and cleanup. A second GPT-5.6 Luna reviewer owns exhaustive mutation coverage and current-inventory arithmetic. Material findings return to the implementation owner for TDD repair and a completely fresh three-reviewer pass.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), Node.js 22, `node:test`, Git source-integrity checks, `zapna-slice-review-verdict`.

---

## Prerequisites And Inputs

- Plan 02A implementation commit and exact parent/head SHAs.
- Active V2-033 spec; Plans 00, 01G, 01H, 02A, and 02.
- Complete Plan 02A diff, TDD RED/GREEN ledger, `exhaustive-coverage.json`, and `source-integrity.json`.
- Historical Plan 01G/01H evidence is read-only context and must remain unchanged.

Stop with `BLOCK_SLICE_SCOPE` if evidence is missing, the working tree is dirty, a forbidden file changed, or a required command cannot run.

## MODEL-ORCHESTRATION Command Ownership

`MODEL-ORCHESTRATION` applies. Run the CPU-heavy current-source exhaustive command once, uncontended, under the Luna exhaustive-coverage scope. Terra and the Luna maintainability reviewer consume that machine-readable result and run only their assigned focused checks unless a specific freshness or disputed-evidence reason requires another full run. Never run simultaneous exhaustive processes.

- Luna coverage owns the focused exhaustive command, the full serial module, inventory arithmetic, exact-once shards, parse/code totals, and the sub-240-second result.
- Luna maintainability owns focused modulo, malformed-result, worker-error, watchdog, termination, join, and cleanup probes.
- Terra owns forbidden-source hashes, source authority, historical-evidence preservation, and ledger reconciliation.

## Review Artifacts

- Create `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/review.md` with all three independent findings and verdicts.
- Create `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/finding-resolution.json`.
- Create `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/verification-commands.json`.
- Create `docs/release/production-readiness/v2-033/reviews/02b-current-source-verifier/exhaustive-review.json` with independently observed inventory, shard, parse, code, timing, and cleanup totals.

## Task 1: Terra Source-Authority And Evidence Review

- [ ] Verify the runner reads checked-in current migration, SQLC source, and manifest and does not substitute fixtures, cached documents, historical counts, or synthetic documents.
- [ ] Verify exact current inventory: 89 units, 6,939 executable tokens, 11 manifest-derived Goose blocks, 24 annotations, and 28,254 mutations.
- [ ] Confirm the only production/tooling changes are `sql-contract.test.mjs`, `exhaustive-runner.mjs`, and `exhaustive-worker.mjs`; forbidden sources and historical Plan 01G/01H evidence are unchanged.
- [ ] Reconcile every ledger statement to fresh command output and return findings first with severity, file/line, proof, and required invariant.

## Task 2: Luna Maintainability And Concurrency Review

- [ ] Verify orchestration and worker behavior are separated into private modules, reuse the existing parser/verifier/mutator, do not duplicate shared SQL logic, and leave the seven-function external interface unchanged.
- [ ] Exercise success, worker error, malformed result, nonzero exit, and watchdog paths. Require first-failure cancellation, termination and awaited exit of unfinished workers, timer cleanup, four joined workers, and zero active workers after cleanup.
- [ ] Verify the parent watchdog is exactly 235 seconds while the test limit remains 240 seconds and every failure path is bounded and fail closed.

## Task 3: Luna Exhaustive-Coverage Review

- [ ] Independently run the verifier and confirm modulo assignment yields fixed shard sizes `7,064/7,064/7,063/7,063` with no overlap or omission.
- [ ] Confirm exactly 28,254 real changed-source parses, 28,254 owning stable-code failures, zero synthetic parses, current-manifest-derived Goose coverage, and total time below 240 seconds.
- [ ] Inspect mutation context in failure reporting and verify a worker cannot claim coverage without reparsing and checking the owning code.

## Required Fresh Verification

The Luna coverage reviewer records command, exit code, duration, summary, and artifact path for the authoritative heavy commands:

```powershell
node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test --test-name-pattern="V2-033" scripts/repo/db-gate.test.mjs
```

The Luna maintainability reviewer records focused failure-path commands. Terra records the source-integrity commands:

```powershell
git diff --exit-code 82f1778af583d7f24551f9c2dca297b18fec8aa2 -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/internal/db/queries/v2_033_import_parser.sql services/core/internal/db/queries_v2_033.go scripts/repo/contracts/v2-033-db-contract.v2.json scripts/repo/db-gate.ts scripts/repo/db-gate.test.mjs tools/gate-runner/src/sql-contract/lexer.mjs tools/gate-runner/src/sql-contract/document.mjs tools/gate-runner/src/sql-contract/contracts.mjs tools/gate-runner/src/sql-contract/mutations.mjs
git diff --check
```

## Finding Resolution And Verdicts

- [ ] Treat reviewer findings as inputs. Reproduce or prove each material finding before repair. Use a separate Terra adjudicator only when a material finding is disputed, repeated, or lacks a clear minimal invariant. The implementation owner uses strict TDD to repair confirmed findings and reruns every Plan 02A command.
- [ ] After a material repair, discard prior approvals and repeat all three read-only reviews against the new head.
- [ ] Record both verdicts. Approval requires `slice_scope_verdict: APPROVE_SLICE_SCOPE` and remains `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Conditional approval is `BLOCK_SLICE_SCOPE`.

## Acceptance Criteria

- [ ] Terra and both Luna scopes ran independently and found no unresolved material issue.
- [ ] Fresh evidence proves the locked current inventory, fixed shards, real parses, owning codes, zero synthetic parses, sub-240-second runtime, and complete worker cleanup.
- [ ] Forbidden sources, historical evidence, and the seven-function external interface are unchanged.
- [ ] Plan 02B records `APPROVE_SLICE_SCOPE` before Plan 02 may approve or Plan 03 may start.
