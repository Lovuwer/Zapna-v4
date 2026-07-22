# V2-071 Advisory And Configuration Independent Review Plan

> **Reviewer mode:** Read-only independent GPT-5.6 Luna, reasoning `xhigh`. Use `zapna-slice-review-verdict` and `ponytail:ponytail`.

**Goal:** Prove Plan 05 is advisory, authorization-safe, idempotent, private, and free of a second transaction or routing authority.

## Inputs And Skills

Read the active spec, AGENTS, foundation guide, Plans 00/05, merge-base diff, V2-004 idempotency/audit code, V2-026 auth patterns, and fresh evidence. Use `code-review`, `codebase-design`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`.

Review only Plan 05 paths in `internal/fulfilmentwindows`; no migration/shared/generated/runtime file may appear. Owning foundations are V2-004/V2-026/V2-050 and V2-071; unmerged V2-014/V2-068 and V2-048 remain forbidden. Write evidence only to `docs/release/production-readiness/v2-071/reviews/05-advisory-config/{review.md,finding-resolution.json,verification-commands.json}`.

Set `BASE_SHA` to the approved Plan 03 commit and `HEAD_SHA` to the Plan 05 candidate. Require both with `git rev-parse --verify`, inspect `git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"`, and fail if `git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"` reports an empty diff.

```powershell
if ([string]::IsNullOrWhiteSpace($env:BASE_SHA) -or [string]::IsNullOrWhiteSpace($env:HEAD_SHA)) { throw 'BASE_SHA and HEAD_SHA are required' }
git rev-parse --verify "$env:BASE_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:HEAD_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"
if ($LASTEXITCODE -eq 0) { throw 'review diff is empty' }
if ($LASTEXITCODE -gt 1) { exit $LASTEXITCODE }
$allowed=@(
  'services/core/internal/fulfilmentwindows/store.go',
  'services/core/internal/fulfilmentwindows/service.go',
  'services/core/internal/fulfilmentwindows/service_test.go',
  'services/core/internal/fulfilmentwindows/mutation.go',
  'services/core/internal/fulfilmentwindows/mutation_integration_test.go',
  'services/core/internal/fulfilmentwindows/http.go',
  'services/core/internal/fulfilmentwindows/http_test.go'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" | Where-Object { $_ -notin $allowed })
if ($unexpected.Count -gt 0) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
```

## Review Checklist

- [ ] Customer own-quote/object authorization and delivery serviceability use trusted facts; pickup bypass is exact.
- [ ] Results are advisory, bounded to Kolkata today/tomorrow, and consume no capacity.
- [ ] Five adapters exist but no route is registered; no OpenAPI/generated/shared file changed.
- [ ] Operator/owner scope comes from the session; body scope injection fails.
- [ ] Template versions are future-only; booked snapshots/times/capacity floor remain immutable.
- [ ] Close may succeed with confirmed bookings but cannot hide, release, or cancel them; it blocks only later admissions.
- [ ] Later-today not-started configuration is allowed; capacity may change down to `booked_count`; destructive booked-slot changes return `confirmed_orders_present`.
- [ ] V2-004 idempotency is reused, tenant-separated, fingerprint-safe, and composed with domain event/audit/stored response through one `db.WithTenant` transaction; exact replay preserves response.
- [ ] The two mutation routes bypass ordinary pre-begin middleware, call `BeginTx` exactly once, and cover ambiguous-commit replay/key-reuse/in-progress.
- [ ] The bounded observer emits only after read/successful commit, suppresses rollback, and cannot fail business behavior.
- [ ] Audit failure rolls back mutation; safe audit and errors contain no PII/raw key.
- [ ] Guards are local V2-071 guards, not V2-048; failure/retry behavior is deterministic.
- [ ] Ports are narrow and deep; no parallel client/router/repository/transaction abstraction or unnecessary worker exists.
- [ ] Unit/integration/race/security evidence is fresh and has no unexplained skips.

## Verdict Loop

- [ ] Return P0-P3 findings with file/line, evidence, failure class, invariant, and owner.
- [ ] Emit `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE`.
- [ ] Emit `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Valid P0-P2 findings require a RED regression test, smallest repair in Plan 05 ownership, fresh affected/full verification, and a new independent review.
- [ ] Use `review-failure-invariants` when a class repeats. Conditional approval blocks.

## Fresh Verification

```powershell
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
rg -n "\\+91[6-9][0-9]{9}|Bearer [A-Za-z0-9._-]+|\"(phone|address|latitude|longitude|raw_idempotency_key)\"\\s*:" services/core/internal/fulfilmentwindows
if ($LASTEXITCODE -eq 0) { throw 'privacy scan found forbidden fixture or payload data' }
if ($LASTEXITCODE -ne 1) { exit $LASTEXITCODE }
git diff --check $env:BASE_SHA...$env:HEAD_SHA
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: commands exit `0`, evidence binds exact SHAs, no required test is skipped, and the local privacy scan is clean. Central security-gate registration belongs to Plan 11.

**Pass condition:** explicit `APPROVE_SLICE_SCOPE` with no valid P0-P2. This permits merging the V2-071 product contract, not production use.
