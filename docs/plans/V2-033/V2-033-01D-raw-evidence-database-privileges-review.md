# V2-033 Raw Evidence Database Privileges Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether Plan 01C enforces least-privilege raw-evidence and cleanup boundaries without stealing V2-004 or V2-026 ownership.

**Architecture:** Read-only Terra and independent GPT-5.6 Luna reviewers run at `xhigh`, inspect the exact Plan 01C commit and live four-identity PostgreSQL evidence, and emit dual verdicts. A separate adjudicator defines any TDD repair; reviewers never edit code or plans.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), PostgreSQL 16.8 ACL/catalog evidence, Go/pgx integration tests, Node DB gate, `zapna-slice-review-verdict`.

---

## Inputs And Exact Artifacts

- Read: active V2-033 spec; V2-004/V2-026 ownership guidance; Plans 00, 01, 01A-01D; Plan 01B approval; Plan 01C base/head SHAs and complete diff; isolated SQLC provenance; separate-role test logs; live ACL report; deployment-dependency statement.
- Create: `docs/release/production-readiness/v2-033/reviews/01d-raw-privileges/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/01d-raw-privileges/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/01d-raw-privileges/verification-commands.json`
- Create: `docs/release/production-readiness/v2-033/reviews/01d-raw-privileges/live-acl-review.json`
- Reviewers must not modify repository files or database definitions outside disposable verification infrastructure.

## Tasks

- [ ] Terra reviews source/ownership boundaries: V2-004 provisions cluster roles, V2-033 grants object privileges only, V2-026 owns actor/capability/case/audit semantics, and support-case raw mode remains unavailable.
- [ ] Terra traces runtime insert/read, raw-executor function, and maintainer function from session identity through context/ACL/function owner/search path/RLS/trigger/result, including hostile cross-scope and marker-spoof flows.
- [ ] Luna independently checks migration precondition atomicity, absence of role creation, column ACL completeness, default/PUBLIC ACLs, owner identities, `SECURITY DEFINER` search paths, schema qualification, exact signatures, revoke/grant order, SQLC raw-return omission, and live catalog assertions.
- [ ] Re-run verification in a disposable PostgreSQL 16.8 cluster. An admin bootstrap must create the three exact application groups as `NOLOGIN` and four distinct test logins as `NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION`, grant only the matching one-group memberships, and keep migrator outside every application group.
- [ ] Require `ZAPNA_TEST_MIGRATOR_DATABASE_URL`, `ZAPNA_TEST_DATABASE_URL`, `ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL`, and `ZAPNA_TEST_MAINTENANCE_DATABASE_URL`. Confirm migration runs only through the migrator DSN and every runtime/raw/maintenance assertion is observed on its matching login connection.
- [ ] Explicitly attempt and record denial of direct raw select, `SELECT *`, `COPY`, raw `RETURNING`, direct delete, role escalation, raw-executor table reads, maintainer table/raw reads, nonterminal cleanup, bad action, marker spoof, context mismatch, capability substitution, case-bound capability, disabled guard, expired capability, and non-staged raw reads.
- [ ] Report findings first with severity, path/line, failure class, proof, and required invariant. Classify as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] If material findings exist, a separate Terra adjudicator writes a minimal TDD repair brief. The Plan 01C owner reproduces RED, repairs one invariant, reruns all verification, and requests a fresh full Terra/Luna review.
- [ ] Record `slice_scope_verdict` exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` while V2-004 deployment role proof is absent. Conditional approval blocks.

## Verification

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|Privileges|RawExecutor|Maintenance)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
git diff --check
```

## Acceptance Criteria

- [ ] No unresolved material ACL, raw evidence, security-definer, cleanup, role-escalation, migration-precondition, ownership, or verifier finding remains.
- [ ] Live evidence binds the three `NOLOGIN` groups, four distinct login DSNs, per-assertion connection identity, actual ACLs/owners/function settings, exact commands/exits, and Plan 01C base/head SHAs.
- [ ] Reviewers made no edits, Plan 01B was already approved, and `slice_scope_verdict: APPROVE_SLICE_SCOPE` is recorded before final Plan 02 review.
- [ ] Production readiness remains `BLOCK_NOT_PRODUCTION_READY` with `external_evidence` classification until V2-004 deployment provisions the required roles.
