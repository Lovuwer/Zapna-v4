# V2-071 Schema And Store Independent Review Plan

> **Reviewer mode:** Read-only. Use independent GPT-5.6 Luna with reasoning `xhigh`, `zapna-slice-review-verdict`, and `ponytail:ponytail` to reject speculative machinery as well as missing safety.

**Goal:** Decide whether Plan 03 is a complete, tenant-safe, collision-free persistence slice. This review cannot approve production readiness.

## Required Inputs And Skills

- Read `AGENTS.md`, V2-071, foundation usage guide, architecture-hardening reservations, Plans 00/03, migration/store diff, and fresh evidence.
- Required skills: `code-review`, `codebase-design`, `golang-database`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `review-failure-invariants` when a failure class repeats.
- Set `BASE_SHA` to the approved Plan 01 implementation commit immediately before Plan 03 and `HEAD_SHA` to the Plan 03 candidate; then validate:

```powershell
if ([string]::IsNullOrWhiteSpace($env:BASE_SHA) -or [string]::IsNullOrWhiteSpace($env:HEAD_SHA)) { throw 'BASE_SHA and HEAD_SHA are required' }
git rev-parse --verify "$env:BASE_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:HEAD_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"; if ($LASTEXITCODE -eq 0) { throw 'review diff is empty' }
if ($LASTEXITCODE -gt 1) { exit $LASTEXITCODE }
$allowed=@(
  'services/core/migrations/202607200071_v2_071_fulfilment_windows.sql',
  'services/core/internal/fulfilmentwindows/store.go',
  'services/core/internal/fulfilmentwindows/store_test.go',
  'services/core/internal/fulfilmentwindows/store_integration_test.go'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" | Where-Object { $_ -notin $allowed })
if ($unexpected.Count -gt 0) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
git diff --stat "$env:BASE_SHA...$env:HEAD_SHA"
git diff "$env:BASE_SHA...$env:HEAD_SHA" -- services/core/migrations/202607200071_v2_071_fulfilment_windows.sql services/core/internal/fulfilmentwindows
```

## Bounded Ownership And Artifacts

- Review only Plan 03's exact migration and `internal/fulfilmentwindows` store paths. The reserved identifier remains `202607200071`; no migration is created by the reviewer.
- Owning foundations are V2-004 RLS/tenant transactions and V2-071 schema; V2-003/V2-014/V2-068 worktree code and V2-048 remain forbidden.
- Create review evidence only at `docs/release/production-readiness/v2-071/reviews/03-schema-store/{review.md,finding-resolution.json,verification-commands.json}`.
- The reviewed facts are the four-table schema, tenant/RLS constraints, append-only events, and read/configuration store. Transaction/retry/rollback behavior remains exactly Plan 03.

## Review Checklist

- [ ] Exactly one collision-free `202607200071` migration; up/down/up is deterministic.
- [ ] Four tables, exact enums/checks/unique keys, immutable booking snapshot, append-only safe events.
- [ ] Every FK and uniqueness boundary includes tenant, store, and outlet; same-tenant cross-store/outlet links fail; delivery/pickup capacity cannot alias.
- [ ] RLS is enabled and forced, with `USING`/`WITH CHECK`; unset/wrong tenant and runtime role tests fail closed.
- [ ] `0 <= booked_count <= capacity`; future config cannot reduce below bookings or mutate booked times.
- [ ] Store has no booking/release/counter-write public authority, caller transaction parameter, handwritten SQLC output, or copied order model.
- [ ] Materialization is bounded/idempotent; no unnecessary worker/cache/trigger/abstraction.
- [ ] Close uses a lock/version, atomically records its event, and may close future admission without changing or hiding confirmed bookings.
- [ ] Migration, unit, integration, race, and tenant-isolation evidence is fresh and unskipped.

## Verdict And Repair Loop

- [ ] Findings first: priority P0-P3, exact file/line, evidence, failure class, required invariant, and owner.
- [ ] Emit `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE`.
- [ ] Emit `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Conditional approval is a block. Classify blockers as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] For every valid P0-P2, return to Plan 03, add a failing regression test, apply the smallest fix, rerun every affected command, and request a fresh independent review.
- [ ] After a repeated class, run `review-failure-invariants` before another fix.

## Fresh Verification

```powershell
corepack pnpm db:migration:check --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { Pop-Location; throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/fulfilmentwindows ./internal/db -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check $env:BASE_SHA...$env:HEAD_SHA
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: every command exits `0`, the real Postgres RLS/concurrency tests are unskipped, and review artifacts bind the exact SHAs and report paths. Missing database or evidence blocks.

**Pass condition:** no valid P0-P2 remains and the explicit slice verdict is `APPROVE_SLICE_SCOPE`. Only then may Plan 05 begin.

## Plan 14 bounded fixture ownership review record

### Reviewed source and ownership

- Reviewed base SHA:
  `56768a6d9f083856ebf7c8268f8af26c46a4cd1b`.
- Immutable source-repair SHA:
  `1c5df2f2e2c15e985be4b636f7f5d5365fe67fb0`.
- Source scope:
  `services/core/internal/fulfilmentwindows/store_integration_test.go` only.
- Ownership decision: V2-071 owns this private test fixture through Plans
  03/04. It is not V2-004 production migration authority and does not widen
  the shared allocator.
- Foundation owner: V2-004 supplies the dedicated authority-test cluster seam;
  V2-071 owns the bounded baseline-plus-V2-071 fixture behavior.
- Forbidden dependencies confirmed absent: V2-048, V2-012, V2-068, repository
  head discovery, and future migrations.

The fixture preserves the explicit 39-entry manifest, literal `goose.UpTo`
head `39`, deliberate wrong-boundary `38` rejection, and exact rollback. It
uses only `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`, creates one cryptographically
unique database plus distinct NOBYPASS owner/runtime logins, attests but never
mutates or drops `zapna_core_runtime`,
`zapna_import_parser_raw_executor`, or
`zapna_import_parser_maintenance`, proves the runtime has no membership,
`SET ROLE`, schema `CREATE`, ownership, superuser, or BYPASSRLS path, and drops
only the allocated database and two roles.

### Verification evidence

Remote development manifest:
`3c9c6eca404770f380b33cc7675553698410dd56d1f58c2afe908b5990726648`.
The changed Go file SHA-256 was
`69d69252c9d34e755e7856b896881cd62060bbeed20d17ebf33eb2109c2401f9`
before and after remote `gofmt`.

```powershell
& $worker run -RemoteCommand "cd '/var/tmp/zapna-v2-004-remediation/dev/3c9c6eca404770f380b33cc7675553698410dd56d1f58c2afe908b5990726648/repo' && set -a && . '/var/tmp/zapna-v2-004-remediation/dev/3c9c6eca404770f380b33cc7675553698410dd56d1f58c2afe908b5990726648/ephemeral/postgres.env' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/fulfilmentwindows -run '^(TestV2071MigrationUpDownUpAndTenantIsolation|TestV2071MigrationFixtureIsBounded|TestV2071FixtureRejectsRuntimeSetRoleReachability)$' -count=1"
```

- Exit code: `0`.
- Result: three passed, zero failed, zero skipped; package time `2.711s`.
- Selected tests:
  `TestV2071MigrationUpDownUpAndTenantIsolation`,
  `TestV2071MigrationFixtureIsBounded`, and
  `TestV2071FixtureRejectsRuntimeSetRoleReachability`.
- Local `git diff --check`: exit `0`.
- Worker cleanup: the focused PostgreSQL container and secret environment file
  were removed; final worker status was `TERMINATED`.

### Independent review

- Reviewer identity: GPT-5.6 Sol forensic reviewer, not Luna. This was the
  explicitly accepted independent Sol substitution for this execution.
- Reasoning effort: `xhigh`.
- Independence/mode: independent of implementation, read-only; no edits,
  commits, pushes, merges, rebases, or test execution.
- Reviewed SHAs:
  `56768a6d9f083856ebf7c8268f8af26c46a4cd1b..1c5df2f2e2c15e985be4b636f7f5d5365fe67fb0`.
- Findings: no P0-P3 findings.
- Confirmed P1 resolution: schema-only isolation was replaced by one disposable
  database and two unique least-privilege roles without changing the bounded
  migration set or rollback contract.
- No focused reproduction was required because no material P0-P2 concern
  remained.

Restoring full-head `goose.Up`, V2-012/V2-068/future inclusion or discovery, a
variable migration head, a caller-supplied/shared database, schema-only
isolation, or allocator widening is forbidden.

slice_scope_verdict: APPROVE_SLICE_SCOPE

production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY

Production remains blocked as `future_full_spec_gate`: V2-004 Plan 15's
combined integration/evidence chain and the full V2-071 production-readiness
review are outside this bounded owner decision.
