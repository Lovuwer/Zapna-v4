# V2-033 Schema RLS And Immutable Staging Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently determine whether Plan 01 plus mandatory repairs 01A-02B safely establish the complete V2-033 persistence boundary.

**Architecture:** Plan 02 R1 is historical `BLOCK_SLICE_SCOPE`: legitimate Plan 01C migration growth made the Plan 01G/01H exhaustive counts stale, so the umbrella review lacked current-source exhaustive proof. After Plan 02A repairs that private execution mechanism and Plan 02B approves it, read-only Terra and Luna reviewers inspect every Plan 01/01A/01E/01G/01C/02A commit and fresh database evidence as one umbrella boundary. Historical Plans 01B, 01F, and Plan 02 R1 remain blocked evidence. Reviewers do not patch.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), Postgres/RLS evidence, `zapna-slice-review-verdict`.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033 spec and Plan 00 control. Any discrepancy blocks slice approval and requires a plan correction before repair.

## Review Inputs And Artifacts

- Input: the accepted planning merge base; every Plan 01, 01A, 01E, 01G, 01C, and 02A implementation/repair commit including `1395997` and `b67ec68`; historical Plan 01B, 01F, and Plan 02 R1 blocks; Plans 01H, 01D, and 02B verdict artifacts; migration; SQLC source/generated output and provenance hash; current-source SQL-contract coverage; DB-gate reports; RLS/concurrency logs; separate-role logs; live ACL/owner/function-security reports; and the complete verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/verification-commands.json`
- Create: `docs/release/production-readiness/v2-033/reviews/02-schema-umbrella/live-acl-review.json`

## MODEL-ORCHESTRATION Command Ownership

`MODEL-ORCHESTRATION` applies. Record one authoritative combined verification run before review. Terra consumes it for schema/spec/ownership and evidence review; one Luna reviewer owns RLS/ACL/security probes; one Luna reviewer owns migration/query/concurrency/verifier probes. Reviewers may run focused independent checks, but must not launch simultaneous exhaustive verification or overlapping disposable PostgreSQL environments.

## Tasks

- [ ] Confirm Plan 02 R1 records `BLOCK_SLICE_SCOPE` and Plan 02B records `APPROVE_SLICE_SCOPE` for the fixed current inventory of 89 units, 6,939 executable tokens, 11 manifest-derived Goose blocks, 24 annotations, and 28,254 real mutation parses. Otherwise stop.
- [ ] Dispatch a read-only Terra `xhigh` review focused on schema fidelity, append-only semantics, same-scope foreign keys, safe/raw projection separation, rollback compatibility, and migration risk.
- [ ] Confirm historical Plans 01B and 01F record `BLOCK_SLICE_SCOPE` and Plans 01H and 01D each record `slice_scope_verdict: APPROVE_SLICE_SCOPE`; otherwise stop without reviewing or starting Plan 03.
- [ ] Dispatch independent Luna `xhigh` reviews split between RLS/authorization/ACLs and migration/query/concurrency/verifier coverage. Supply the active spec, Plans 00/01/01A-02B, the complete commit range, and fresh evidence.
- [ ] Require findings first with severity, file/line, failure class, proof, and required invariant. Ignore formatting and speculative refactors.
- [ ] Confirm a disposable admin bootstrap creates the three application groups as `NOLOGIN`, four distinct non-superuser/non-bypass login identities, and only the three matching group memberships. Require all four named DSNs, migration only through the migrator DSN, and runtime/raw/maintenance assertions only through their matching DSNs.
- [ ] Confirm real-role tests deny no-context/cross-scope access, `SELECT raw_values_json`, `SELECT *`, `COPY`, raw `RETURNING`, direct delete, cross-group role escalation, and cleanup bypass; and prove only the fixed raw-reader and maintenance functions perform their bounded operations.
- [ ] Confirm finalization uses the exact migrator-owned `VOLATILE SECURITY DEFINER` PL/pgSQL signature, safe fixed search path, runtime-only execute grant, and return contract, a standalone parent lock followed by a separately snapshotted child count and CAS update, zero-child failure/cancel transitions, trigger-owned timestamp/count/version invariants, exact index definitions, semantic query mutation coverage, UUID keysets, and staged-only downstream visibility.
- [ ] Confirm object ownership, raw/maintenance `SECURITY DEFINER` settings, `search_path=pg_catalog,pg_temp`, schema qualification of every `public` object, revoked `PUBLIC` execute, and exact grants against live Postgres catalogs.
- [ ] Treat findings as inputs and reproduce or prove material behavior before repair. Use a separate Terra adjudicator only for disputed, repeated, or materially ambiguous findings. The Plan 01 owner applies confirmed repairs one at a time and records the test that fails before each fix.
- [ ] Run fresh Terra/Luna review after repairs. Promote any repeated failure class into a DB constraint, exact query surface, test, or gate before approval.
- [ ] Record both verdicts using `zapna-slice-review-verdict`; full production readiness remains blocked.

## Authoritative Combined Verification

Run this block once, serially, before dispatching reviewers. Reviewers consume its machine-readable evidence and add only focused probes for their assigned surfaces.

```powershell
node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
corepack pnpm db:migration:check --report json --spec V2-033
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|Privileges|RawExecutor|Maintenance)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved slice-owned RLS, immutability, migration, raw-access, or verifier finding remains.
- [ ] Plan 02 R1 remains historical `BLOCK_SLICE_SCOPE`, and Plan 02B records `APPROVE_SLICE_SCOPE` before this review starts.
- [ ] Plan 02 reviewed all Plan 01, 01A, 01E, 01G, 01C, and 02A commits and the separate-role live-database evidence, not only the original Plan 01 commit.
- [ ] Reviewers made no code changes; repairs and evidence are committed by the implementation owner to the same draft PR.
- [ ] `slice_scope_verdict: APPROVE_SLICE_SCOPE` and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` are recorded before Plan 03 starts; conditional approval is `BLOCK_SLICE_SCOPE`.
