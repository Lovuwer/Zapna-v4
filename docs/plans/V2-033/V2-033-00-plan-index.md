# V2-033 Parser And Staging Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the narrow Phase 1 CSV/XLSX parser and immutable staging boundary between V2-029 clean uploads and V2-035/V2-025 review flows.

**Architecture:** V2-033 extends the accepted V2-004 tenant/RLS/idempotency/worker runtime, V2-026 capability and audit controls, and V2-050 route/generated-client lifecycle. The original implementation/review sequence remains, with mandatory decision-complete repair pairs inserted before the final Plan 02 umbrella review; no parser output can publish catalog or stock records.

**Tech Stack:** Go 1.26.4, `encoding/csv`, Excelize v2.11.0, Huma v2, chi v5, pgx v5, goose v3, sqlc, Postgres 16.8 forced RLS, River workers, OpenAPI/Redocly, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Authority And Precedence

1. The active source of truth is `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md` together with `docs/specs/00-phase1-workflow-map.md` and `docs/agent-guides/v2-foundation-spec-usage.md`.
2. `specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md` is supplemental only for compatible parser mechanics: 50 MiB input, 50,000 rows, 10 sheets, 1,000,000 cells, 300-second timeout, safe decoding/canonicalization, header aliases, paise/fixed-scale quantity rules, and fixture oracle structure.
3. The supplemental spec does not authorize adapter registries, certification, Tally/Marg/InfoShoppe implementations, V2-048, V2-051, V2-052 program scope, `erp_import.*` contracts, old ERP routes, TSV/XLS/XML/JSON/ZIP, live transports, local agents, credentials, writeback, or canonical apply.
4. If any plan, review note, test, or implementation conflicts with the active spec, stop that slice, follow the active spec, correct the plan on the active delivery branch, and only then resume. Plans never override specs.
5. A scrubbed representative pilot CSV/XLSX plus expected header inventory and checksum is required before actual pilot-sheet support can be marked complete. Synthetic aliases alone do not satisfy that requirement.

## Foundation Usage Evidence

- Owning product/spec slice: V2-033 Phase 1 CSV/XLSX Parser And Staging Boundary.
- API/runtime/RLS/idempotency/workers: V2-004; extend `services/core/internal/db`, `internal/idempotency`, `internal/jobs`, `internal/api`, and `internal/httpserver`.
- Database cluster-role provisioning: V2-004; V2-033 may require and verify named database roles and object privileges, but never creates a production cluster role or a substitute deployment bootstrap.
- Plan 01A requires the V2-004-owned `zapna_core_runtime` `NOLOGIN` group before the V2-033 migration runs, uses a separate migrator login and runtime login in disposable verification, and owns only V2-033 object/function grants. Plan 01C later adds the raw-executor and maintenance role preconditions and raw-evidence ACLs.
- Auth/capability/audit: V2-026; use existing capability metadata, protected-route guard, support case binding, and audit writers.
- Route/OpenAPI/generated clients: V2-050; use `RouteRecord`, `/v1`, internal API versioning, OpenAPI snapshots, and the existing TypeScript client.
- Release evidence/gates: V2-001/V2-004/V2-050 tooling under `scripts/repo`, `scripts/launch`, and `docs/release/production-readiness`.
- Upload dependency: V2-029 clean `stock_sheet` or `fresh_produce_sheet` readiness DTO and verified byte source. The readiness kind is the sole authority for V2-033 `import_kind`; clients, jobs, and parser options cannot select or override it. The ready DTO intentionally carries no internal `scan_state`; parse-start consumes metadata only, and the worker alone drains/checks the byte source. V2-029 fresh-produce compatibility and its bounded review evidence landed on `main` at `c15e18b7d1cacf907942e8c15556e34233805a4e`. Its missing external staging/production evidence remains a production-readiness blocker, not a blocker to implementing or merging this disabled V2-033 compatibility slice.
- Downstream contract owners: V2-035 receives scrubbed samples only; V2-025 receives staged references and safe candidate values only; V2-024 remains canonical after approved apply.
- Forbidden/deferred foundation: V2-048 is not a Phase 1 dependency. No new route, auth, flag, upload, event, retention, adapter, or catalog foundation is introduced.

## Historical Plans 01-21 Execution And Review Protocol

- [ ] Use `using-git-worktrees`, `test-driven-development`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review` for every implementation slice.
- [ ] Use `zapna-with-tenant` for all RLS data access and worker units; `zapna-idempotency-pattern` for parse-start and worker commands; `zapna-pii-scrubber-india` for raw rows, samples, logs, support, telemetry, and evidence; `zapna-paise-discipline` for MRP and selling-price candidates.
- [ ] Record every verification command, exit code, pass/fail summary, and artifact path. A missing database, upstream V2-029 contract, pilot fixture, staging service, reviewer verdict, or operational artifact is a blocker, not a pass.
- [ ] Every implementation plan is followed immediately by its paired review plan. Do not begin the next implementation plan until the prior review records `APPROVE_SLICE_SCOPE`.
- [ ] Reviewers are read-only. A Terra reviewer performs the deep spec/data-flow pass and independent GPT-5.6 Luna reviewer(s) perform the repository-mandated code review. Use `high` reasoning by default and `xhigh` for RLS, migrations, raw-value privacy, XLSX safety, auth/idempotency, and worker atomicity.
- [ ] If a material finding exists, a separate Terra adjudicator verifies it and writes a minimal TDD repair brief. The implementation owner evaluates the brief with `receiving-code-review`, reproduces the issue, patches one invariant at a time, verifies, and requests fresh Terra/Luna review.
- [ ] If the same failure class appears twice, use `review-failure-invariants`: revise this index or the slice plan, add an executable invariant, and split the slice when needed. Do not continue local patching against an incomplete plan.
- [ ] Slice reviews emit both `slice_scope_verdict` and `production_readiness_verdict`. Only Plan 21 may emit `APPROVE_PRODUCTION_READY`.

## Historical Plans 01-21 Single Draft PR Delivery Workflow

- [ ] Create one isolated worktree from the accepted planning commit on branch `codex/v2-033-parser-staging`.
- [ ] Plan 01 creates the first verified implementation commit, pushes the branch, and opens one draft PR to `main` titled `feat: implement V2-033 parser staging`.
- [ ] Every implementation, review repair, verification ledger, review artifact, and readiness commit lands on that branch and PR. Do not create per-slice PRs or replacement branches.
- [ ] Before each slice, verify the worktree branch equals the draft PR head and the PR still targets `main`.
- [ ] Keep the PR draft while any slice or full-scope verdict is blocked. Mark it ready only after Plan 21 records `APPROVE_PRODUCTION_READY`; do not auto-merge.

## Split Triggers

Stop and add another implementation/review pair before executing a slice when any condition is true:

- It cannot be implemented, freshly verified, and committed in one focused agent session.
- It crosses more than one primary production boundary, such as persistence plus public API or CSV plus XLSX.
- It cannot be reviewed against one bounded diff with one independent command set.
- Its required upstream contract is absent and completing it would create a parallel foundation.
- A repeated finding class shows the planned invariant, ownership boundary, or verifier is incomplete.

Update the execution table and coverage matrix on the same draft PR before continuing. Never hide a split inside an oversized commit.

### Split Trigger Evidence Recorded 2026-07-11

Plan 01 reached the repeated-failure trigger: authorization boundary findings, insert/finalize concurrency findings, and verifier mutation gaps recurred across implementation commit `1395997` and repair commit `b67ec68`. Those failures cross two independently reviewable boundaries: database state/finalization correctness and database object privileges/raw-evidence access. Plans 01A-01D are therefore mandatory corrections, not optional follow-up. Plan 02 cannot approve the original Plan 01 diff in isolation, and Plan 03 cannot start until the active repaired gates in the ordered table approve.

Plan 01A review then found the same authorization/verifier failure class again at implementation commit `b21948d`: `SECURITY INVOKER` left runtime mutation dependent on direct table `UPDATE`, insert invariants were incomplete, concurrency tests were not bounded against hangs, and regex gates did not prove the executable expressions they claimed. The adjudicated mechanism replaces every runtime parse-run mutation with migration-owned fixed `SECURITY DEFINER` functions, removes runtime direct `UPDATE`, moves the runtime-role precondition and separate migrator/runtime identities into Plan 01A, and requires live catalog/ACL plus mutation-complete verifier evidence in Plan 01B. This correction supersedes every earlier Plan 01A/01B reference to an invoker finalizer.

Two independent Plan 01B review rounds then reproduced executable drift accepted by the V2-033-local normalizers and regex/body slicers. The repeated class includes graph edges, function/query scope, return declaration/projection order, count/version expressions, indexes, grantees/membership, actor binding, downstream scope, initial state, and function security/qualification. Plan 01B is therefore historical `BLOCK_SLICE_SCOPE`; it must not receive a third local patch loop. Plans 01E-01F replace that approach with a reusable token-aware SQL-contract deep module, exact versioned manifest, exhaustive token/unit mutations, and live full-return assertions. Plan 01C cannot start until Plan 01F records `APPROVE_SLICE_SCOPE`.

Plan 01F then returned `BLOCK_SLICE_SCOPE` after six material classes showed that the deep module's first implementation still verified synthetic mutated documents, under-modeled SQLC directives and Goose boundaries, recursively interpreted non-code dollar data, incompletely modeled PostgreSQL literal/identifier semantics, misclassified unquoted-identifier case, and lacked trustworthy real-source/performance evidence. Plans 01G-01H supersede the Plan 01E mutation-verification mechanism while retaining its deep module and seven-function interface. Plan 01C cannot start until Plan 01H records `APPROVE_SLICE_SCOPE`; Plan 01F remains historical blocked evidence.

Plan 02 R1 then returned `BLOCK_SLICE_SCOPE` because its exhaustive evidence still represented the historical Plan 01G/01H source. Legitimate Plan 01C migration growth changed the current inventory to 89 units, 6,939 executable tokens, 11 Goose blocks, 24 annotations, and 28,254 mutations, while the old single-process check and evidence remained tied to the earlier source. Plans 02A-02B must add bounded current-source four-worker verification without changing production SQL, the manifest, the DB-gate adapter, or the seven-function SQL-contract interface. Plan 02 cannot approve and Plan 03 cannot start until Plan 02B records `APPROVE_SLICE_SCOPE`.

## Ordered Plan Pairs

| Order | Implementation plan | Required paired review | Dependency |
| --- | --- | --- | --- |
| 01 | Schema, forced RLS, immutable staged rows | Approval deferred to repaired umbrella Plan 02 | V2-004 DB foundation |
| 01A-01B | Fixed definer-only parse-run mutations, state/finalization concurrency, runtime ACL, and semantic verifier hardening | Independent state/query/index/function-security review (`xhigh`) | Plan 01 implementation committed; V2-004 runtime-role provisioning contract |
| 01E-01F | Reusable token-aware SQL-contract module, exact manifest, exhaustive drift mutations, and live return assertions | Terra plus two Luna deep-module/coverage reviews (`xhigh`) | Historical Plan 01B block and repeated verifier-failure adjudication |
| 01G-01H | Authoritative real-source reparsing, manifest v2, SQLC/Goose structure, contextual dollar bodies, exact PostgreSQL lexical semantics, and bounded exhaustive evidence | Terra plus two Luna maintainability/grammar/coverage reviews (`xhigh`) | Historical Plan 01F block and six adjudicated verifier findings |
| 01C-01D | Raw-evidence executor/maintenance roles, raw ACLs, raw reader, and maintenance boundary | Independent privilege/function-security review (`xhigh`) | 01H approved; V2-004 raw/maintenance role provisioning contract |
| 02A-02B | Current-source inventory, fixed four-shard exhaustive reparsing, owning-code proof, bounded worker cleanup, and evidence review | Terra plus two Luna source/maintainability/coverage reviews (`xhigh`) | Historical Plan 02 R1 block; 01H and 01D approved |
| 02 | Umbrella schema/RLS/immutability approval over Plan 01 plus all mandatory repairs | Terra/Luna final slice review (`xhigh`) | 01H, 01D, and 02B approved |
| 03-04 | Domain states, guards, errors, normalization, hashes | Spec/paise/determinism review (`high`) | 01H, 01D, 02B, and 02 approved |
| 05-06 | Streaming CSV and fixture oracles | Encoding/limits/row-evidence review (`high`) | 03 approved |
| 07-08 | XLSX safety preflight and streaming rows | Workbook/adversarial safety review (`xhigh`) | 03 approved |
| 09-10 | Parse-start API, V2-029 readiness, enqueue | Auth/idempotency/upstream-boundary review (`xhigh`) | 01, 03, V2-029 contract |
| 11-12 | Exact-run tenant-derived River worker, verified-source spooling, and atomic finalization/supersession | Retry/partial-write/concurrency/recovery review (`xhigh`) | 05, 07, 09 approved; V2-004 River schema provisioned externally |
| 13-14 | Safe summary and staged-row read APIs | Raw-value/support/pagination review (`xhigh`) | 11 approved |
| 15-16 | Scrubbed sample and staged-ref handoffs | Privacy/authority/service-auth review (`xhigh`) | 11 approved |
| 17-18 | OpenAPI, generated client, drift/forbidden gates | Contract/source-truth review (`high`) | 09, 13, 15 approved; user-authorized development/staging override at local `main` `2090411`; V2-029 production certification remains a Plan 21 blocker |
| 19-20 | Observability, privacy, rollback and evidence | Operational production-risk review (`xhigh`) | 01-18 approved |
| 21 | Independent full production-readiness review | Final verdict only | 01-20 approved |
| 22-23 | Import-kind domain and template validation compatibility | Independent parser/validation review (`codex-auto-review`, `xhigh`) | Historical 01-21 implementation; V2-029 fresh-produce readiness on `main` |
| 24-25 | Forward-only immutable `import_kind` persistence and SQL-contract compatibility | Independent migration/RLS/definer-contract review (`codex-auto-review`, `xhigh`) | 23 approved |
| 26-27 | Parse-start, worker, read, sample, and handoff lineage propagation | Independent tenant/idempotency/retry/failure-path review (`codex-auto-review`, `xhigh`) | 25 approved |
| 28-29 | Shared OpenAPI and generated-client compatibility | Independent contract/source-truth review (`codex-auto-review`, `high`) | 27 approved; V2-050 Plan 10 approved against the exact Plan 09 head |
| 30-31 | Compatibility evidence, observability, rollback, and fixture ledger | Independent evidence/privacy/operations review (`codex-auto-review`, `xhigh`) | 29 approved |
| 32 | Independent current-spec compatibility review | Final bounded-slice and production-readiness verdicts | 31 approved |

## Current-Spec Compatibility Addendum

Plans 22-32 append the compatibility work omitted by the historical Plan
01-21 implementation. They do not reopen completed parser, upload, catalog, or
release foundations.

For Plans 22-32 only, this addendum supersedes the historical single-draft-PR
and per-pair Terra/Luna workflow above. Execute on the queue-assigned isolated
`codex/` branch, create scoped local commits, do not push or open a PR, and
land the review-clean commits into `main` without squashing. Independent
forensic/code reviews use `codex-auto-review`; Terra remains read-only authority
for architecture, adjudication, and the final production-readiness decision.
Plan 32 owns the one combined compatibility checkpoint. Historical Plan 00
verification remains evidence for Plans 01-21 and is not rerun unless a
material compatibility defect requires a focused reproduction.

- `import_kind` is a closed V2-033 lineage enum with exactly
  `stock_sheet|fresh_produce_sheet`. It is copied from the tenant-scoped V2-029
  readiness record, persisted once, rechecked when the worker opens the source,
  and never accepted from a client or job payload.
- The forward migration backfills each historical parse run from its exact
  tenant/store/outlet/upload lineage. It fails closed on missing, ambiguous, or
  invalid upload evidence before adding the check and `NOT NULL`; it never
  defaults an unknown row to `stock_sheet` and never edits an applied migration.
- Kind changes template validation and deterministic parser lineage only. Both
  kinds continue to produce advisory staged evidence for V2-035/V2-025 and
  cannot publish catalog or stock.
- Fresh-produce MRP is optional. Ordinary-sheet MRP remains subject to the
  accepted “where legally/commercially applicable” rule; V2-033 must not invent
  a pilot-specific required-header inventory or turn header aliases into mapping
  authority. The parser records `optional|conditional` policy, validates
  present recognized values, and leaves missing/ambiguous evidence for
  downstream review without changing row state.
- Fixed-pack quantity candidates must be whole-pack values represented at scale
  three (`N.000`). A resolved non-whole quantity is safe row-level parser
  evidence, not an authorization to discard raw evidence, and leaves all
  canonical data unchanged.
- Actual pilot-template certification remains blocked until scrubbed
  representative ordinary and fresh CSV/XLSX fixtures, checksums, and accepted
  header inventories are supplied through the existing external-evidence
  authority. Synthetic compatibility fixtures prove repository behavior only.
- Every implementation checkpoint is followed immediately by its paired
  independent review. Confirmed P0-P2 findings are repaired and freshly
  reviewed before the next checkpoint; P3 findings are recorded without
  blocking the bounded slice.
- Plan 28 has two hard ancestors: Plan 27 must approve the exact Plan 26 runtime
  head, and V2-050 Plan 10 must record a review-clean combined slice verdict
  against the exact V2-050 Plan 09 head. The Plan 09/10 commits must be present
  in Plan 28 ancestry before generation or compatibility commands run.

### Compatibility Plan Review Repair Record

The first independent `codex-auto-review` and Terra plan pass blocked the draft
on four material classes. The repaired plans now make each checkpoint
independently executable:

- Plan 22 adds kind-aware parser APIs without breaking the current worker;
  Plan 26 performs the production cutover and proves the old bridge is unused.
- Plan 24 derives/verifies kind and checksum from exact scoped V2-029 lineage
  for both rolling v1 inserts and additive v2 inserts, so `NOT NULL` does not
  break the pre-Plan-26 binary and a wrong valid kind cannot become immutable.
- Ordinary MRP absence records conditional policy rather than a parser error;
  V2-025/V2-024 retain applicability authority.
- Plan 24 is expand-only and `Down` always fails without mutation; operational
  rollback retains the additive schema. Every review artifact has a coordinator
  recorder distinct from the read-only reviewer, and Plan 32 names the exact
  compatibility-classification command and external-only nonzero semantics.

## Active Contract Invariants

- Data records are `stock_import_parse_run`, immutable `stock_import_staged_row`, and private `import_parser_guard_policy`, all tenant/store/outlet scoped and forced-RLS protected.
- Public routes are exactly `POST /v1/imports/parse-runs`, `GET /v1/imports/parse-runs/{parse_run_id}`, and `GET /v1/imports/parse-runs/{parse_run_id}/rows`.
- Internal routes are exactly `GET /v1/internal/imports/parse-runs/{parse_run_id}/sample` and `GET /v1/internal/imports/parse-runs/{parse_run_id}/handoff`.
- Mutating APIs require `Idempotency-Key`. Internal routes require service identity, tenant scope, purpose audit, and `X-Internal-API-Version: 1`.
- Stable public problem codes are exactly: `import_parser.upload_not_ready`, `import_parser.unsupported_file_type`, `import_parser.file_too_large`, `import_parser.too_many_rows`, `import_parser.unsafe_xlsx_features`, `import_parser.duplicate_headers`, `import_parser.no_data_rows`, `import_parser.wrong_store_or_outlet`, and `import_parser.feature_disabled`.
- Guard keys/defaults are exactly: `import.parser.enabled=false`, `import.parser.xlsx.enabled=false`, `import.parser.safe_raw_values.enabled=false`, and `import.parser.emergency_stop=false`.
- Parser states are `created -> upload_verified -> parsing -> staged`, with terminal/recovery states `failed_upload_not_ready`, `failed_unsafe_file`, `failed_parser_error`, `cancelled`, and `superseded`.
- Before compatibility cutover, runtime state writes use the fixed
  migration-owned v1 transition/claim/finalize `SECURITY DEFINER` signatures.
  Plan 24 adds shape-compatible v2 counterparts carrying immutable kind, and
  Plan 26 moves every production caller to v2 while v1 remains the rolling
  bridge. Both versions enforce equivalent tenant, runtime-role, state, lock,
  ACL, and fixed-search-path invariants; runtime and `PUBLIC` retain no direct
  `stock_import_parse_run UPDATE`.
- Raw cell strings and source headers are restricted evidence. Candidate values are advisory: MRP/selling price are integer paise, stock quantity is a fixed-scale decimal string, unknown headers remain preserved, and V2-035/V2-025 decide mapping/approval.
- Staged rows, samples, suggestions, uploads, caches, and search data are never catalog, stock, publish, or checkout authority.

## Spec Coverage Matrix

| Active V2-033 area | Owning plans |
| --- | --- |
| Core data model, forced RLS, immutable evidence baseline | 01, final umbrella 02 |
| Exact database transition graph, definer-only transition/claim/finalize signatures, runtime role/ACL, zero-child failure/cancel, separate-statement finalization, serialized inserts/finalization, insert/update trigger invariants, bounded hostile tests, UUID keysets, live catalog evidence | 01A and historical 01B, final umbrella 02 |
| Reusable PostgreSQL/PLpgSQL/Goose/SQLC contract parsing, authoritative changed-source reparsing, manifest v2/fingerprints, exact directives/boundaries, contextual lexical semantics, exhaustive token/unit mutations, stable drift codes, thin DB-gate adapter, and live full-return assertions | historical 01E-01F, repaired 01G-01H, current-source execution 02A-02B, final umbrella 02 |
| V2-004-provisioned raw-executor and maintenance `NOLOGIN` groups, raw column ACL, fixed raw-reader function, maintenance cleanup function, four-identity combined evidence | 01C-01D, final umbrella 02 |
| Stable errors, guards, states, capabilities, candidate normalization, row hashes | 03-04 |
| CSV parsing, encodings, headers, blank/error rows, 50 MiB/50,000-row limits | 05-06 |
| XLSX streaming, hidden sheets, formulas, macros, links, 10-sheet/1,000,000-cell limits | 07-08 |
| Parse-run creation, V2-029 readiness, scope, audit, idempotency | 09-10 |
| Reused River runtime, exact-run tenant reload, transactional idempotency, verified seekable spool, ignored-blank evidence, checkpoints, atomic visibility/supersession, and crash recovery | 11-12 |
| Summary/rows APIs and authorized safe raw-value access | 13-14 |
| V2-035 scrubbed sample and V2-025 staged-reference handoff | 15-16 |
| V2-050 route records, OpenAPI, generated client, source-truth/forbidden gates | 17-18 |
| Metrics, logs, privacy, emergency stop, rollback, fixtures, release evidence | 19-20 |
| Definition of Done and independent production verdict | 21 |
| Closed kind domain, template-aware MRP/whole-pack diagnostics, and deterministic kind-bound parser evidence | 22-23 |
| Forward-only kind backfill, immutability, RLS/definer/SQLC projections, and SQL-contract drift coverage | 24-25 |
| Trusted readiness-to-worker propagation, retry/idempotency binding, and safe read/sample/handoff lineage | 26-27 |
| Additive OpenAPI/generated-client response compatibility with no client-owned kind | 28-29 |
| Bounded telemetry, fixture provenance, rollback/readiness evidence, and external-blocker classification | 30-31 |
| Final current-spec bounded-slice and independent production-readiness verdicts | 32 |

## Historical Plans 01-21 Reusable Slice Implementation Prompt

```text
Set the concrete slice identifier from the execution table, then implement only that V2-033 slice on branch codex/v2-033-parser-staging and the existing draft PR.
Read AGENTS.md, the active docs/specs V2-033 file, this index, the named implementation plan, and its paired review plan. The active spec wins every discrepancy.
Use codebase-memory-mcp before text search. Extend V2-004/V2-026/V2-050 and the accepted V2-029 contract; do not create parallel foundations.
Use the mandatory skills named by the plan, TDD, fresh verification evidence, and one scoped commit. Stop if V2-029, Postgres, the pilot fixture, or another required contract is absent.
Push the same draft PR, then run the paired Terra/Luna review. Do not begin the next implementation plan until APPROVE_SLICE_SCOPE.
```

## Historical Plans 01-21 Reusable Paired Review Prompt

```text
Set the concrete slice identifier from the execution table, then review that V2-033 slice against AGENTS.md, the active docs/specs V2-033 source, Plan 00, the slice plan, the merge-base diff, and fresh verification evidence.
This is production-risk review, not style review. Reviewers are read-only and must not patch.
Terra: deep spec, architecture, data-flow, and failure-mode review. Luna: independent repository-mandated code review. Use xhigh for RLS, migrations, privacy, XLSX safety, auth/idempotency, and worker atomicity; otherwise high.
Return findings first with severity, file/line, failure class, evidence, and required invariant. Classify blockers as slice_owned, inherited_global, external_evidence, or future_full_spec_gate.
Return slice_scope_verdict and production_readiness_verdict. Conditional approval is a block.
If findings exist, route them to a separate Terra adjudicator for a minimal TDD repair brief; implementation remains with the slice owner. Re-review after verified fixes.
```

## Historical Plans 01-21 Final Verification

Final verification is ineligible to support Plan 03 or later work until review artifacts for Plans 01H, 01D, and 02B record `APPROVE_SLICE_SCOPE` and Plan 02 records its umbrella `APPROVE_SLICE_SCOPE`. Plans 01B, 01F, and Plan 02 R1 remain historical `BLOCK_SLICE_SCOPE`. The Plan 01C production-readiness classification remains `external_evidence` blocked until the deployment environment proves that V2-004 provisions the three required database roles before the V2-033 migration runs.

### External Evidence Authority Invariant

Plans 19-21 must not treat repository-authored JSON flags, dummy digests, actor
names, `synthetic: false`, or `self_attested: false` as trusted evidence.

- Pilot CSV/XLSX, V2-029 readiness, V2-004 role provisioning, and staging
  rollback evidence require one closed-schema detached signature manifest
  outside the repository. The manifest must bind the exact artifact paths and
  SHA-256 digests and verify against an Ed25519 public trust root supplied by
  the protected execution environment, never by the evidence itself.
- The rollback smoke must read trusted input outside the repository, reject
  unknown fields and private data, and bind every assertion to the signed
  manifest. The documented command fails closed when that external input or
  trust root is absent.
- Repository-generated observability, security, and forbidden-scope artifacts
  require exact SHA-256 bindings in the verification ledger. Mutating an
  artifact without updating its bound digest must fail readiness even when the
  evidence directory is an allowed checkout-stamp carrier.
- Production approval requires a separate detached signed review attestation
  bound to the exact review, reviewer packet, checkout, reviewer subject, and
  implementation-owner subject. Its public trust root must be independent of
  the implementation evidence and supplied by the protected review
  environment.
- Focused hostile tests must prove locally fabricated evidence, unknown
  fields, PII, altered artifacts, self-review, wrong keys, and stale or
  mismatched digests fail closed.

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./internal/importparser ./internal/db ./internal/jobs ./internal/api ./internal/httpserver -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|Privileges|RawExecutor|Maintenance)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json
corepack pnpm api:lint --report json --spec V2-033
corepack pnpm api:generate --report json --spec V2-033
corepack pnpm api:check-drift --report json --spec V2-033
corepack pnpm api:compat --report json --spec V2-033
corepack pnpm repo:observability -- --spec V2-033 --report json
corepack pnpm repo:security -- --spec V2-033 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001
corepack pnpm production-readiness:pack -- --spec V2-033 --out docs/release/production-readiness/v2-033/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-033 --packet docs/release/production-readiness/v2-033/reviewer-packet.md --report json
```

## Historical Plans 01-21 Acceptance Criteria

- [ ] Every active spec requirement maps to an implementation/review pair and no supplemental retired scope is planned.
- [ ] Every slice is independently testable, committable, reviewable, and blocked rather than stubbed when a foundation is absent.
- [ ] Every paired review uses read-only Terra and Luna reviewers plus the separate adjudication/repair workflow.
- [ ] Historical Plans 01B, 01F, and Plan 02 R1 remain blocked; Plans 01H, 01D, and 02B approve their bounded repair diffs; then Plan 02 approves the combined Plan 01/01A/01E/01G/01C/02A commit range and separate-role evidence before Plan 03 starts.
- [ ] V2-004 remains the sole owner of production database-role provisioning; V2-026 remains the sole owner of actor, capability, support-case, and audit semantics.
- [ ] One future draft PR contains all V2-033 implementation and review commits.
- [ ] Production remains blocked until the pilot fixture, upstream contracts, staging/rollback evidence, all slice verdicts, and Plan 21 approval exist.
