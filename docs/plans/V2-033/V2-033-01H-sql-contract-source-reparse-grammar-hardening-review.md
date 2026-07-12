# V2-033 SQL Contract Source-Reparse And Grammar Hardening Review Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `requesting-code-review`, `review-failure-invariants`, and `zapna-slice-review-verdict` for this read-only review. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether Plan 01G repairs every historical Plan 01F blocker through the shared production module, with exhaustive real-source evidence and no production SQL drift.

**Architecture:** Terra and two independent GPT-5.6 Luna reviewers operate read-only at `xhigh`. Terra owns finding/evidence traceability; one Luna owns deep-module/source-reparse/lexer/parser maintainability; the second Luna owns exhaustive mutations, manifest v2, adapter integration, performance, and source integrity.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), Node.js ESM, `node:test`, PostgreSQL/PLpgSQL/Goose/SQLC grammar contracts, SHA-256, `zapna-slice-review-verdict`.

> **Current adjudicated verdict:** `slice_scope_verdict: BLOCK_SLICE_SCOPE`; `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Plan 01G must receive the narrow canonical SQLC and owned-Goose-annotation repair below, followed by a completely fresh Plan 01H review. This does not create a new plan pair.

---

## Inputs And Artifacts

- Read: active V2-033 spec; Plans 00, 01E, historical blocked 01F, 01G, and 01H; Plan 01G base/head SHAs; complete diff; manifest v2; module/adapter tests; corrected 01E evidence; 01F finding resolution; 01G verification/coverage evidence.
- Create: `docs/release/production-readiness/v2-033/reviews/01h-sql-contract/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/01h-sql-contract/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/01h-sql-contract/verification-commands.json`
- Reviewers must not modify source, tests, manifests, plans, adapters, or evidence.

> Long term maintainability is a core priority. If you add new functionality, first check if there is shared logic that can be extracted to a separate module. Duplicate logic across multiple files is a code smell and should be avoided. Don't be afraid to change existing code. Don't take shortcuts by just adding local logic to solve a problem.

## Tasks

- [ ] Before implementation, confirm Plan 01G records the exact narrow repair: canonical SQLC directives use exactly `-- name: <ASCII query name> :<lowercase allowlisted cardinality>` with one ASCII space at both separators; every directive-like malformed comment fails closed even beside valid directives.
- [ ] Confirm the centralized Goose annotation grammar recognizes only exact `Up`, `Down`, `StatementBegin`, `StatementEnd`, `NO TRANSACTION`, `ENVSUB ON`, and `ENVSUB OFF`; every `+goose`-like candidate is owned and unknown/malformed candidates fail closed.
- [ ] Confirm manifest v2 owns the ordered full Goose annotation inventory. Adding valid `NO TRANSACTION`, `ENVSUB ON`, or `ENVSUB OFF` must parse but fail manifest verification; `ContractMutant`, `StatementBegun`, and `+gooseStatementBegin` must fail parsing.
- [ ] Confirm the repair preserves the seven-function external interface and thin adapter and does not add a general grammar, LANGUAGE C behavior, lexer changes, production SQL changes, or unrelated cleanup.

- [ ] Confirm Plan 01F remains `BLOCK_SLICE_SCOPE`, all six findings are present in finding-resolution evidence, and Plan 01G explicitly supersedes its mechanism without rewriting historical commands/exits/timings/hashes.
- [ ] Terra maps each 01F finding to Plan 01G RED evidence, implementation invariant, passing command, coverage count, and stable owning code.
- [ ] Luna maintainability applies the deletion test and confirms the same seven-function interface remains. Reject any parser, canonicalizer, SQLC/Goose structure, mutation, or synthesized-failure duplicate in adapters/tests.
- [ ] Luna source-reparse review proves `contractMutationDocument`, `changed.document`, and test-side document synthesis are absent; every changed migration/query source passes through `parseSqlContractDocument` before verification; parse errors retain immutable mutation context and owning stable code.
- [ ] Luna grammar review independently probes exact SQLC v1.29 names/cardinalities and remove/duplicate/move/name/cardinality/malformed directive mutations.
- [ ] Luna grammar review independently probes exact current Goose Up/Down and nine balanced nonnested StatementBegin/End blocks, ownership/order, and every add/remove/move/duplicate/all-pairs/table-DDL-wrap boundary mutation.
- [ ] Luna lexer review probes contextual recursion only for CREATE FUNCTION/PROCEDURE AS or DO bodies, atomic ordinary dollar data, benign delimiter names, all locked string/identifier prefixes, doubled/even-odd escaping, adjacent-newline concatenation, and fail-closed malformed inputs.
- [ ] Confirm exactly five benign families: whitespace, comments, SQL keyword case, dollar-delimiter name, and unquoted identifier case. Confirm quoted identifier, string, and ordinary dollar-data case/content drift fails.
- [ ] Luna mutation/evidence review recomputes manifest v2 hashes/counts and requires `real_parse_attempts == all_source_changing_mutations`, `synthetic_document_attempts == 0`, complete SQLC/Goose/five-family counts, deterministic shards/workers, and wall time below 240 seconds without sampling.
- [ ] Re-run the focused, full-module, adapter, and migration commands. Verify `git diff --exit-code 7fadb71...` for all three forbidden production files and recompute their SHA-256 values.
- [ ] Findings first: severity, file/line, failure class, proof, required invariant, and classification (`slice_owned`, `inherited_global`, `external_evidence`, `future_full_spec_gate`).
- [ ] Any material finding requires separate Terra adjudication, TDD repair by the Plan 01G owner, fresh verification, and a fresh full Terra/two-Luna review.
- [ ] Record `slice_scope_verdict` exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`, plus `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Conditional approval blocks.
- [ ] The current `BLOCK_SLICE_SCOPE` may change only after the narrow repair has fresh RED/GREEN evidence, a fresh uncontended full module run below 240 seconds, refreshed manifest/evidence hashes, unchanged production-source proof, and a full fresh Terra/two-Luna Plan 01H review.

## Verification

```powershell
node --test tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
git diff --check
git diff --exit-code 7fadb71da7b72d5f360a3962c68e75edebedacdb -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/internal/db/queries/v2_033_import_parser.sql services/core/internal/db/queries_v2_033.go
Get-FileHash -Algorithm SHA256 services/core/migrations/202607110033_v2_033_import_parser.sql, services/core/internal/db/queries/v2_033_import_parser.sql, services/core/internal/db/queries_v2_033.go
```

## Acceptance Criteria

- [ ] Every Plan 01F finding is closed by an executable Plan 01G invariant and independently reproduced evidence.
- [ ] The module remains deep with the same seven-function interface and no caller/test duplication.
- [ ] All changed real sources are reparsed; synthetic document/failure paths are absent.
- [ ] Manifest v2, SQLC directives, Goose structure, contextual dollar parsing, lexical semantics, and five benign families are exact and fail closed.
- [ ] Exhaustive real-source verification completes below 240 seconds with complete counts and no sampling.
- [ ] Production migration, query, and generated Go are byte-identical to the Plan 01G base.
- [ ] Plan 01H records `APPROVE_SLICE_SCOPE` before Plan 01C begins; production readiness remains blocked.
