# V2-033 Immutable Import-Kind Persistence Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether Plan 24 safely persists an exact immutable import kind and exposes it through complete tenant-scoped database projections.

**Architecture:** One read-only `codex-auto-review` reviewer performs the equivalent Luna migration/RLS/concurrency/evidence pass at `xhigh` against the exact Plan 24 commit, ordered SQL-contract sources, and disposable PostgreSQL evidence. Confirmed P0-P2 findings return to the Plan 24 owner for minimal TDD repair and fresh review; the reviewer never edits.

**Tech Stack:** `codex-auto-review` (`xhigh`), PostgreSQL 16.8, Goose, sqlc, pgx integration tests, Node SQL-contract exhaustive gate, `zapna-slice-review-verdict`.

---

## Review Inputs And Artifacts

- Read: `AGENTS.md`; active V2-029/V2-033 specs; V2 foundation guide; Plans 00, 01-02B, 22-25; exact Plan 24 base/head diff; migration collision/applied-state scan; SQLC provenance; cloud logs; live contract report.
- Coordinator records after the read-only review:
  `docs/release/production-readiness/v2-033/reviews/25-import-kind-persistence/review.md`,
  `finding-resolution.json`, `verification-commands.json`, and
  `live-contract-review.json`.
- Reviewer is read-only and must not modify repository files, migrations, manifests, generated output, or database definitions outside disposable verification.

## Tasks

- [ ] Verify exact base/head SHAs, expected worktree status, scoped diff, reserved migration ID, predecessor-migration zero diff, SQLC source/generated hashes, and fresh command artifacts.
- [ ] Prove the upgrade and every old/v2 insert copy or verify kind and checksum
  from exactly one `upload_object` with identical
  tenant/store/outlet/upload ID and eligible stock/fresh kind. Reproduce
  missing, cross-scope, ambiguous, invalid-kind, and checksum-mismatch evidence
  and verify failure leaves no partial schema/row/idempotency result.
- [ ] Prove the new column has no default, is `NOT NULL`, accepts only the two kinds, and is protected by the established immutable trigger for runtime and owner identities.
- [ ] Inspect the insert-lineage trigger function's owner, `prosecdef`, fixed
  search path, qualified objects, tenant-context/runtime-role checks, callable
  ACLs, bounded errors, and same-transaction exact upload lookup. Prove direct
  function invocation and cross-scope existence probing are impossible.
- [ ] Verify the PostgreSQL return-type rule is respected: v1 functions and signatures remain intact; additive v2 resolve/transition/claim/finalize functions preserve exact arguments, bodies, locks, state/failure behavior, `SECURITY DEFINER`, fixed search path, owner, membership checks, revoke/grant order, and add kind in one return position.
- [ ] Trace the unchanged v1 queries and additive `*V2` create/get,
  resolve/transition/claim/finalize, and handoff-count projections to generated
  scan order. Prove the old binary remains compatible after Plan 24 and no star
  projection, positional mismatch, client/queue kind authority, or per-row kind
  duplication exists.
- [ ] Re-run stock and fresh happy paths plus old-shape derived insert, v2
  verified insert, kind/checksum mismatch, conflicting retry, concurrent
  conflicting insert, direct update, state-transition race, supersession,
  finalization, and rollback/reapply tests. Confirm no accepted row's kind
  changes after creation.
- [ ] Prove `Down` always fails with
  `v2_033_import_kind_expand_only`, leaves every schema/data object unchanged,
  and has no session-setting or code-first bypass. Reapply of the committed
  head is the only database action in rollback/recovery verification.
- [ ] Re-run cross-tenant/store/outlet denial and inspect forced-RLS policies, table/function ACLs, owners, `prosecdef`, `proconfig`, raw-column access, and maintenance access. Kind must not become an RLS or authorization selector.
- [ ] Review the updated `v2-033-db-contract.v2.json` and exhaustive runner. Prove all three ordered migrations and the real query source are reparsed, every existing stable-code family remains covered, v1/v2 duplicate function units are distinguishable, and mutations to scoped backfill, kind immutability, return declarations/bodies, SQLC `AS` lists, grants, source order, or generated projections fail.
- [ ] Prove the schema-v2 compatibility extension does not weaken single-migration callers, PostgreSQL lexical handling, Goose/SQLC ownership, mutation bounds, worker cleanup, or historical mutation evidence.
- [ ] Report findings first with severity, path/line, failure class, proof, and required invariant. Classify blockers as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] Reproduce or prove every proposed P0-P2 before repair. The Plan 24 owner applies the smallest TDD repair, reruns affected and required cloud verification, and requests a fresh `codex-auto-review` `xhigh` review.
- [ ] Record `slice_scope_verdict` exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`. Conditional approval blocks.
- [ ] After the reviewer returns, the coordinator transcribes the immutable
  reviewer output and evidence ledger into the named artifacts without
  changing the verdict or reviewer identity.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
node --test --test-name-pattern="V2-033.*ordered migration|V2-033.*import kind|current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test --test-name-pattern "V2-033" scripts/repo/db-gate.test.mjs
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033.*(ImportKind|Queries|Contract)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportKindCompatibility" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Local deterministic checks:

```powershell
git diff --check
git diff -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/migrations/202607160033_v2_033_parse_worker.sql
```

The second command must print no diff.

## Acceptance Criteria

- [ ] No valid P0-P2 migration, scoped-backfill, immutability, RLS, tenant, definer-security, ACL, return-shape, SQLC, idempotency, concurrency, rollback, or gate-coverage finding remains.
- [ ] Live evidence binds exact source and stored kinds, failure atomicity, v1 preservation, v2 projections, owners/ACLs/search paths, forced RLS, command exits, artifact paths, and reviewed base/head SHAs.
- [ ] The active v2 manifest remains mutation-complete over ordered real sources, and the reviewer made no edits.
- [ ] `slice_scope_verdict: APPROVE_SLICE_SCOPE` is recorded before Plan 26 begins; full production remains blocked on later runtime/contract/evidence plans and external pilot/staging evidence.
