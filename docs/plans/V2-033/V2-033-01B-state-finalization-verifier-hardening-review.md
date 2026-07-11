# V2-033 State Finalization And Verifier Hardening Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Preserve the historical independent review that found Plan 01A's database behavior acceptable but its local semantic-verifier coverage incomplete.

**Architecture:** Two completed read-only review rounds returned `BLOCK_SLICE_SCOPE` because executable drift remained accepted. This plan is historical evidence and must not receive a third local regex/normalization repair. The adjudicated repair is Plans 01E-01F; Plan 01C remains blocked until Plan 01F approves.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), PostgreSQL 16.8, Go/pgx, Node DB gate, `zapna-slice-review-verdict`.

---

## Inputs And Exact Artifacts

- Read: active V2-033 spec, Plans 00, 01, 01A, and 01B; Plan 01A base/head SHAs; complete diff; generated-file provenance hashes; command ledger; real-Postgres logs.
- Create: `docs/release/production-readiness/v2-033/reviews/01b-state-finalization/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/01b-state-finalization/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/01b-state-finalization/verification-commands.json`
- Read and bind: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/live-transition-acl-report.json`
- Read and bind: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/postgres-test.log`
- Reviewers must not modify migration, query, generated, gate, test, or plan files.

## Tasks

- [x] Record historical `slice_scope_verdict: BLOCK_SLICE_SCOPE` and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` after two independent review rounds reproduced accepted executable drift.
- [x] Classify the repeated failure mode as verifier coverage/architecture rather than isolated missing regexes and trigger the mandatory Plan 01E-01F split.
- [ ] Do not change this historical verdict to approval. Plans 01E-01F own the replacement verifier and fresh approval gate.

- [ ] Terra traces the exact transition graph, zero-child failure/cancel rule, initial-insert invariant, insert/finalize conflict behavior, and the PL/pgSQL finalizer's three separate volatile statements. Confirm the child count obtains a READ COMMITTED snapshot only after the standalone parent `FOR UPDATE` completes, then review trigger-owned real timestamp/count/version expressions and the Plan 11 ownership boundary.
- [ ] Luna independently reviews all three exact mutation-function signatures/argument and return order, `VOLATILE SECURITY DEFINER`, safe search path/schema qualification, migrator ownership, runtime membership/context checks, direct-`UPDATE` denial, exact execute ACLs, pg lock modes, SQLC-only function calls, rejection of same-statement CTE finalization, typed UUID keysets, exact index definitions, mutation-source assertions, and bounded test determinism. Use a second Luna when concurrency and verifier surfaces cannot fit one bounded review.
- [ ] Re-run the exact Plan 01A verification commands below in disposable PostgreSQL 16.8 using distinct migrator and runtime logins. Prove the runtime group is `NOLOGIN`, both logins and the group are `NOSUPERUSER NOBYPASSRLS`, runtime is a member, migrator is not, migrations run only as migrator, and direct runtime `UPDATE` is denied.
- [ ] Query live `pg_roles`, `pg_class`, `pg_proc`, `pg_namespace`, `has_table_privilege`, and exact-signature `has_function_privilege`. Review `prosecdef=true`, `proconfig={search_path=pg_catalog, pg_temp}`, migrator ownership, `PUBLIC` execute denial, runtime-only execute, and runtime/PUBLIC parse-run `UPDATE` denial. Bind the reviewed implementation head SHA, generated-file hashes, live report, and complete bounded PostgreSQL logs into the review artifacts.
- [ ] Require hostile tests to record distinct backend PIDs, statement timeouts, bounded channel receives and goroutine joins, immediate rollback cleanup, and observed lock waits; a hang, leaked transaction, missing PID distinction, or unbounded receive is `BLOCK_SLICE_SCOPE`.
- [ ] Report findings first with severity, path/line, failure class, executable evidence, and required invariant. Classify each as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] If a material finding exists, a separate Terra adjudicator writes only a minimal TDD repair brief in `finding-resolution.json`. The Plan 01A owner uses `receiving-code-review`, reproduces RED, applies one invariant repair, reruns all checks, and requests fresh Terra/Luna review.
- [ ] Record `slice_scope_verdict` as exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`, plus `production_readiness_verdict` as `BLOCK_NOT_PRODUCTION_READY`. Conditional approval is `BLOCK_SLICE_SCOPE`.

## Verification

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|StateGraph|RuntimeMutations|InsertInvariants|FinalizeCounts|HostileOrdering)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
git diff --check
```

## Acceptance Criteria

- [ ] No unresolved material state, initial-insert, role/ACL/function-security, post-lock snapshot, signature, zero-child failure/cancel, trigger expression, bounded-concurrency, pagination, index, semantic-gate, or Plan 11 boundary finding remains.
- [ ] Review artifacts bind the reviewed base/head SHAs, exact commands/exits, database role attributes/membership, owners, `prosecdef`, `proconfig`, exact table/function privileges, complete PostgreSQL logs, and generated-file hashes.
- [ ] Historical outcome remains `BLOCK_SLICE_SCOPE`. Plan 01F, not Plan 01B, must record `APPROVE_SLICE_SCOPE` before Plan 01C begins.
