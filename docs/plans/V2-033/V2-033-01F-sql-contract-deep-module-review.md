# V2-033 SQL Contract Deep Module Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `requesting-code-review`, `review-failure-invariants`, and `zapna-slice-review-verdict` to execute this read-only review plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether Plan 01E replaces the repeatedly incomplete local verifier with a reusable, fail-closed, mutation-complete SQL-contract module and trustworthy live return-contract evidence.

**Architecture:** One Terra and two independent GPT-5.6 Luna reviewers operate read-only at `xhigh`. Terra reviews contract coverage and evidence fidelity; one Luna reviews deep-module maintainability, lexer/parser failure behavior, and duplication removal; the second Luna reviews exhaustive token/unit mutations, manifest inventory/fingerprints, live full-return tests, and adapter integration.

> **Historical verdict:** `slice_scope_verdict: BLOCK_SLICE_SCOPE`; `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Six material classes were adjudicated: synthetic mutation documents bypassed authoritative reparsing; SQLC directive/cardinality structure was incomplete; Goose boundary structure was incomplete; dollar bodies were not contextual; PostgreSQL literal/identifier/case semantics were incomplete; and exhaustive real-source/performance evidence was not trustworthy. Plans 01G-01H supersede the failed mechanism. Plan 01C remains blocked.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), Node.js ESM, `node:test`, PostgreSQL 16.8, Go/pgx, SQLC v1.29.0, `zapna-slice-review-verdict`.

---

## Inputs And Exact Artifacts

- Read: active V2-033 spec; Plans 00, 01A, historical 01B, 01E, and 01F; Plan 01E base/head SHAs; complete diff; manifest; module tests; adapter tests; Go tests; verification ledger; coverage report; SQLC provenance; disposable PostgreSQL logs.
- Create: `docs/release/production-readiness/v2-033/reviews/01f-sql-contract/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/01f-sql-contract/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/01f-sql-contract/verification-commands.json`
- Reviewers must not modify source, tests, manifests, generated files, plans, or evidence.

## Tasks

- [ ] Confirm historical Plan 01B remains `BLOCK_SLICE_SCOPE`, its failed coverage claim is not silently rewritten, and Plan 01C has not started.
- [ ] Terra traces every repeated R2 review finding to a manifest unit, stable drift code, executable mutation family, and evidence count. Terra verifies commands, exits, hashes, commit SHAs, and disposable-database evidence against actual artifacts.
- [ ] Luna maintainability review applies the deletion test: deleting `tools/gate-runner/src/sql-contract/` must force shared complexity back into callers. Reject duplicate tokenization, normalization, slicing, fingerprinting, or mutation logic in `db-gate.ts` or `db-gate.test.mjs`.
- [ ] Luna maintainability review tests strings, quoted identifiers, nested comments, arbitrary valid dollar delimiters, Goose sections, SQLC directives/placeholders/casts, benign transforms, malformed input, and ambiguous inventory. Any silent fallback, regex-only structure parsing, or fail-open behavior blocks.
- [ ] Luna mutation review independently samples and recomputes manifest unit order, token counts, and SHA-256 fingerprints; checks every executable token insert/delete/replace/adjacent swap and every unit add/omit/duplicate/reorder changes source and fails its owning stable code; and confirms benign transforms remain equivalent.
- [ ] Luna mutation review checks that adapter tests are representative only, use shared mutation helpers, and prove stable-code/report propagation without duplicating exhaustive module tests.
- [ ] Luna mutation review checks Transition and Claim live-return tests use pairwise-distinct UUID sentinels and assert every returned field across declaration, database return, SQLC projection, and generated scan order.
- [ ] Confirm the migration, SQLC source, and generated Go did not change. If they changed without a separate adjudication artifact, return `BLOCK_SLICE_SCOPE`.
- [ ] Re-run Plan 01E verification from a clean checkout and a disposable Postgres 16.8 instance with distinct migrator/runtime identities. Bind complete logs and dispose only reviewer-owned resources.
- [ ] Report findings first with severity, file/line, failure class, executable evidence, required invariant, and classification: `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] Any material finding requires separate Terra adjudication and a new TDD repair by the Plan 01E implementation owner, followed by full fresh Terra/two-Luna review. Reviewers never patch.
- [ ] Record `slice_scope_verdict` exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`, and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Conditional approval is a block.

## Verification

```powershell
node --test tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='<distinct disposable migrator DSN>'
$env:ZAPNA_TEST_DATABASE_URL='<distinct disposable runtime DSN>'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|StateGraph|RuntimeMutations|InsertInvariants|FinalizeCounts|HostileOrdering|FullReturnContract)" -count=1 -timeout=90s; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
git diff --check
```

## Acceptance Criteria

- [ ] Every repeated verifier failure class is covered by exact manifest inventory, exhaustive source-changing token/unit mutations, and its stable code.
- [ ] The module presents the locked small interface, earns depth/leverage/locality, and callers contain no duplicate SQL-contract logic.
- [ ] Malformed or ambiguous PostgreSQL/PLpgSQL/Goose/SQLC input fails closed; only the four named benign transform classes retain fingerprints.
- [ ] Manifest inventory, order, token counts, fingerprints, coverage totals, live return assertions, SQLC provenance, and evidence ledgers are independently reproducible.
- [ ] No production SQL drift was hidden inside the verifier repair.
- [ ] Terra and both Luna reviewers made no repository edits and record `APPROVE_SLICE_SCOPE` before Plan 01C begins.
