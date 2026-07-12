# V2-033 SQL Contract Source-Reparse And Grammar Hardening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `codebase-design`, `test-driven-development`, `systematic-debugging`, `review-failure-invariants`, and `verification-before-completion` task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Repair every Plan 01F blocker without widening the SQL-contract module's seven-function interface: every source-changing mutation must be reparsed from changed SQL, structural SQLC/Goose contracts must be exact, PostgreSQL lexical behavior must fail closed, and the exhaustive real-source proof must complete in less than 240 seconds.

**Architecture:** Retain the deep module and the exact seven-function external interface established by Plan 01E. `parseSqlContractDocument` is the sole authoritative source-to-document parser. Mutation helpers return changed migration/query source plus immutable mutation context, and verification reparses those changed sources through the same parser used by the production DB-gate adapter. PostgreSQL, PL/pgSQL, Goose, SQLC, canonicalization, and mutation knowledge stays inside `tools/gate-runner/src/sql-contract/`; adapter and tests do not synthesize parsed documents or mirror mutation logic.

**Tech Stack:** Node.js 22.16.0 ESM, `node:test`, TypeScript repository gate adapter, SHA-256, PostgreSQL 16.8, PL/pgSQL, Goose v3, SQLC v1.29.0.

---

## Source, Scope, And Maintainability Boundaries

- Read and obey the active V2-033 spec, Plan 00, Plan 01E, historical blocked Plan 01F, this plan, and Plan 01H. The active spec wins discrepancies.
- Foundation ownership remains V2-001 release/gates, V2-004 database/runtime/RLS, V2-026 auth/capability/audit, and V2-050 routes/clients. Do not introduce a parallel foundation.
- Forbidden: V2-029 integration, Plan 01C, Plan 03+, V2-048, ERP/POS adapters, local agents, Tally writeback, Frappe-family runtime, and catalog publication.
- Never modify `services/core/migrations/202607110033_v2_033_import_parser.sql`, `services/core/internal/db/queries/v2_033_import_parser.sql`, or `services/core/internal/db/queries_v2_033.go`. If a production-source hash changes, stop with `NEEDS_CONTEXT`.
- Preserve the exact seven-function interface from Plan 01E:

```js
tokenizePostgres(source, options?)
parseSqlContractDocument({ migrationSource, querySource })
canonicalizeContractUnit(unit)
verifySqlContractManifest(document, manifest)
snapshotSqlContractManifest(document, definition)
mutateContractUnit(document, unitId, mutation)
generateExecutableTokenMutations(document, manifest)
```

> Long term maintainability is a core priority. If you add new functionality, first check if there is shared logic that can be extracted to a separate module. Duplicate logic across multiple files is a code smell and should be avoided. Don't be afraid to change existing code. Don't take shortcuts by just adding local logic to solve a problem.

## Historical Plan 01F Verdict And Failure Classes

Plan 01F is `BLOCK_SLICE_SCOPE` with `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Its six slice-owned finding classes are promoted to executable invariants here:

1. **Synthetic mutation verification:** mutations attached `changed.document` built by `contractMutationDocument`, so exhaustive checks could verify a test-side document rather than reparse changed production-shaped SQL.
2. **Incomplete SQLC structure:** manifest v1 did not own exact query names/cardinalities or all malformed/remove/duplicate/move/name/cardinality directive mutations supported by SQLC v1.29.
3. **Incomplete Goose structure:** `Up`/`Down` and `StatementBegin`/`StatementEnd` ownership, order, balance, nesting, and boundary mutations were not first-class contract structure.
4. **Non-contextual dollar bodies:** arbitrary dollar strings were recursively interpreted as SQL even when they were ordinary data; function/procedure/DO body context was not exact.
5. **Incomplete PostgreSQL lexical semantics:** prefixed strings/identifiers, escape parity, adjacent newline concatenation, and case-drift families were incomplete; unquoted identifier case was incorrectly treated as executable drift rather than benign PostgreSQL folding.
6. **Evidence and performance mismatch:** the exhaustive proof reported synthetic-document attempts and did not prove all real-source mutations were reparsed within the 240-second budget.

## Locked Source-Reparse Contract

- Delete `contractMutationDocument` and every `changed.document` result.
- `mutateContractUnit` returns only source-changing `migrationSource`, `querySource`, and immutable `mutationContext`. It must assert at least one source changed.
- Every token, executable-unit, SQLC-directive, and Goose-boundary mutation reparses its changed sources with `parseSqlContractDocument` before calling `verifySqlContractManifest`.
- Parse errors from changed sources carry the immutable mutation context and the owning stable `DRIFT-DB-V2-033-*` code. A parse failure is a successful fail-closed mutation result only for that owning code.
- Tests may not manufacture parsed units, failure results, or mirror parser/mutation behavior. Caching is limited to the unchanged companion source and immutable manifest data.
- Full real-source exhaustive verification must finish in less than 240 seconds. Optimize the same production parser or use deterministic bounded sharding over the same parser. Sampling, weakening mutations, or a test-only parser is forbidden.

## Manifest V2 And SQLC Directive Contract

- Replace `scripts/repo/contracts/v2-033-db-contract.v1.json` with `scripts/repo/contracts/v2-033-db-contract.v2.json`; v1 remains only in Git history.
- Every query unit records exact `sqlc_name` and SQLC v1.29 cardinality. Supported cardinalities are the exact v1.29 set accepted by the repository's SQLC input contract; any other or malformed directive fails closed.
- Treat each `-- name: Name :cardinality` directive as owned structure rather than a benign comment.
- Generate and verify directive mutations for remove, duplicate, move, name change, cardinality change, and malformed forms. All source-changing directive mutations must be reparsed and fail the owning stable code.
- Exact unit order and directive ownership must remain deterministic across snapshots and verification.

### Plan 01H Narrow SQLC Repair

Plan 01H found that the shared SQLC parser still accepted noncanonical spacing and could ignore some directive-like malformed comments. The adjudicated repair is intentionally narrow and remains inside Plan 01G; no new plan split is permitted.

- The only valid directive spelling is exactly `-- name: <ASCII query name> :<lowercase allowlisted cardinality>` with no leading or trailing characters and exactly one ASCII space after `name:` and between the query name and cardinality.
- `<ASCII query name>` is exactly `[A-Za-z_][A-Za-z0-9_]*`.
- The cardinality is one of the existing SQLC v1.29 allowlist entries and must already be lowercase.
- Every line comment that is SQLC-directive-like must be owned by the shared SQLC grammar. A malformed candidate fails closed even when valid directives coexist in the same document; it may never be downgraded to a benign comment.

## Goose Structure Contract

- Parse `-- +goose Up`, `-- +goose Down`, `-- +goose StatementBegin`, and `-- +goose StatementEnd` as first-class ordered structural tokens before SQL comment elision.
- The current V2-033 migration owns exactly nine balanced, nonnested `StatementBegin`/`StatementEnd` blocks in `Up`; `Down` is excluded from executable contract units but must be structurally present and ordered.
- Preserve exact boundary-to-unit ownership and source order.
- Mutations cover removing, adding, moving, and duplicating each boundary; removing every pair; and wrapping table DDL in a new pair. Missing, extra, nested, crossed, or ambiguously owned boundaries fail closed under the owning stable code.

### Plan 01H Narrow Goose Repair

- The only recognized canonical annotations are exactly `-- +goose Up`, `-- +goose Down`, `-- +goose StatementBegin`, `-- +goose StatementEnd`, `-- +goose NO TRANSACTION`, `-- +goose ENVSUB ON`, and `-- +goose ENVSUB OFF`.
- Every line comment that is `+goose`-like is owned by one centralized annotation parser. Unknown or malformed candidates, including `ContractMutant`, `StatementBegun`, and `+gooseStatementBegin`, fail closed rather than becoming benign comments.
- The document and manifest v2 own the complete ordered canonical Goose annotation inventory. `NO TRANSACTION`, `ENVSUB ON`, and `ENVSUB OFF` are valid grammar but are absent from the accepted V2-033 source; injecting any of them must parse and then fail manifest verification as structural drift.
- This repair does not introduce a general Goose grammar or change LANGUAGE C handling, the PostgreSQL lexer, production SQL, or unrelated verifier behavior.

## Contextual Dollar-Quote Contract

- Dollar-quoted content is atomic by default, preserving exact content and token class while treating delimiter-name spelling as benign.
- Recurse into a dollar body only when the outer statement is `CREATE FUNCTION ... AS`, `CREATE PROCEDURE ... AS`, or `DO` and the dollar body is the executable code body.
- Never reinterpret nested dollar-looking text inside an ordinary dollar-data value or inside a body token unless the contextual grammar identifies a new supported executable body.
- Alternate valid delimiter names remain fingerprint-equivalent; ordinary dollar-data content changes remain executable drift.

## PostgreSQL Lexer Contract

- Preserve exact prefix and content for standard strings plus `E/e`, `U&`, `B/b`, `X/x`, and `N/n` string classes and `U&` quoted identifiers.
- Handle doubled quotes and E-string backslash escaping with exact even/odd parity; malformed or unterminated input fails closed.
- Implement PostgreSQL adjacent string-literal concatenation only when literals are separated by whitespace containing at least one newline. Same-line adjacent literals remain separate tokens and malformed/ambiguous combinations fail closed.
- The five explicitly benign families are: whitespace, comments, SQL keyword case, dollar-delimiter name, and unquoted identifier case under PostgreSQL folding.
- Quoted-identifier case, string-content case, and ordinary dollar-data content/case changes are executable drift.

## Strict TDD Tasks

### Task 1: Record REDs for all Plan 01F findings

- [ ] Add one or more focused interface tests for each of the six finding classes before production changes.
- [ ] Add exact RED cases for every adjudicated SQLC directive, Goose boundary, contextual dollar, prefixed literal/identifier, escape-parity, newline concatenation, and five-family benign/drift requirement.
- [ ] Run focused tests and record expected non-zero commands, exit codes, and failure summaries in the Plan 01G evidence. Tests must fail through the production module interface, not synthesized results.

### Task 2: Make source reparsing authoritative

- [ ] Delete `contractMutationDocument` and `changed.document`; change mutations to source plus context only.
- [ ] Route every mutation through `parseSqlContractDocument` and then manifest verification, including fail-closed parse errors with owning context/code.
- [ ] Remove test-side synthesized failures and mutation mirrors. Refactor shared behavior into the existing deep module rather than adding adapter-local logic.

### Task 3: Implement manifest v2 and structural grammars

- [ ] Implement exact SQLC directive parsing/cardinality ownership and all directive mutation families.
- [ ] Implement exact Goose section/block parsing, ownership, ordering, balance/non-nesting, and boundary mutation families.
- [ ] Snapshot deterministic manifest v2 from the real sources, review it, and update the adapter to load only v2.

### Task 4: Implement contextual lexical semantics

- [ ] Make dollar-body recursion contextual and ordinary dollar data atomic.
- [ ] Support all locked literal/identifier prefixes, exact escape behavior, and adjacent-newline concatenation.
- [ ] Implement the five benign families while preserving case drift for quoted identifiers, strings, and ordinary dollar data.

### Task 5: Exhaustive real-source verification and performance

- [ ] Run every source-changing mutation by reparsing changed real sources. Require `real_parse_attempts == all_source_changing_mutations` and `synthetic_document_attempts == 0`.
- [ ] Keep the complete run under 240 seconds; record wall time, shard count, worker count, deterministic shard assignment, per-family counts, and any cache limited to unchanged companion source/manifest.
- [ ] Do not sample or weaken the mutation matrix to meet the budget.

### Task 6: Adapter, evidence, and source-integrity proof

- [ ] Keep `db-gate.ts` a thin file/report adapter and `db-gate.test.mjs` representative. No SQL parsing/mutation logic may be duplicated there.
- [ ] Correct Plan 01E evidence narratives as superseded/synthetic-only where applicable without changing historical commands, exit codes, timings, hashes, or source results.
- [ ] Create `docs/release/production-readiness/v2-033/reviews/01f-sql-contract/finding-resolution.json` and record the six findings, `BLOCK_SLICE_SCOPE`, and Plan 01G supersession.
- [ ] Create Plan 01G coverage and verification artifacts with real-parse/synthetic counts, exact SQLC directive and Goose boundary counts, five benign-family counts, sharding/timing/worker data, manifest v2 hash, and unchanged production-source hashes.
- [ ] Run targeted tests, full module under 240 seconds, exact adapter command, migration gate, range diff check, explicit production-file `git diff --exit-code`, and source hashes.

## Verification

```powershell
node --test tools/gate-runner/src/sql-contract/sql-contract.test.mjs --test-name-pattern "source reparse|SQLC directive|Goose|dollar|literal|identifier|concatenation|benign"
node --test tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
git diff --check
git diff c5ae226^..HEAD -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/internal/db/queries/v2_033_import_parser.sql services/core/internal/db/queries_v2_033.go
git diff --exit-code 7fadb71da7b72d5f360a3962c68e75edebedacdb -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/internal/db/queries/v2_033_import_parser.sql services/core/internal/db/queries_v2_033.go
Get-FileHash -Algorithm SHA256 services/core/migrations/202607110033_v2_033_import_parser.sql, services/core/internal/db/queries/v2_033_import_parser.sql, services/core/internal/db/queries_v2_033.go
```

The range-diff command must show only the already-reviewed Plan 01E range relative to its own base; the explicit `7fadb71...` diff must be empty for Plan 01G. SQLC regeneration is unnecessary unless unexpected production-source drift appears; any such drift is `NEEDS_CONTEXT`.

## Acceptance Criteria

- [ ] The existing deep module and seven-function interface remain; all shared logic stays behind that seam.
- [ ] Every source-changing mutation reparses changed real source through `parseSqlContractDocument`; no synthetic document path remains.
- [ ] Manifest v2 owns exact SQLC directive/cardinality and Goose section/block structure and rejects every locked mutation family.
- [ ] Contextual dollar bodies and PostgreSQL literal/identifier/concatenation semantics satisfy all exact cases and fail closed.
- [ ] Exactly five benign families retain fingerprints; quoted/string/dollar-data case/content drift fails.
- [ ] Exhaustive verification records zero synthetic attempts, reparses every changed source, and completes in less than 240 seconds without sampling.
- [ ] Production migration, query, and generated Go hashes remain unchanged from `7fadb71...`.
- [ ] Plan 01G evidence is reproducible and Plan 01C remains blocked until Plan 01H records `APPROVE_SLICE_SCOPE`.
