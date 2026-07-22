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
