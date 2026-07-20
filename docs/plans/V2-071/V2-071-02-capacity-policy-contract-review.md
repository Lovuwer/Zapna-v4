# V2-071 Capacity Policy Contract Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `code-review`, `zapna-slice-review-verdict`, and `verification-before-completion`. Reviewers are read-only.

**Goal:** Independently prove Plan 01 is deterministic, spec-complete for its bounded rule scope, and safe for future V2-068 consumption.

**Architecture:** One GPT-5.6 Luna `high` reviewer checks code/tests; a second independent reviewer checks the active spec and fixture contract. Neither edits files.

**Tech Stack:** GPT-5.6 Luna, Go unit/race tests, JSON fixture validation.

---

## Review Inputs And Artifacts

- Input: V2-071 active spec, Plan 00, Plan 01, merge-base diff, commit list, and fresh command ledger.
- Create: `docs/release/production-readiness/v2-071/reviews/01-policy/review.md`
- Create: `docs/release/production-readiness/v2-071/reviews/01-policy/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-071/reviews/01-policy/verification-commands.json`

## Required Skills

- Reviewer: `dispatching-parallel-agents`, `code-review`, `codebase-design`, `golang-testing`, `zapna-slice-review-verdict`.
- Repair owner only: `receiving-code-review`, `test-driven-development`, `systematic-debugging`, `ponytail:ponytail`, `verification-before-completion`.

## Tasks

- [ ] Pin `BASE_SHA` to the accepted planning commit and `HEAD_SHA` to the Plan 01 implementation commit; confirm the three-dot diff contains only Plan 01 paths.
- [ ] Execute the SHA pin, fail on invalid/empty/out-of-scope diff:

```powershell
if ([string]::IsNullOrWhiteSpace($env:BASE_SHA) -or [string]::IsNullOrWhiteSpace($env:HEAD_SHA)) { throw 'BASE_SHA and HEAD_SHA are required' }
git rev-parse --verify "$env:BASE_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:HEAD_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"
if ($LASTEXITCODE -eq 0) { throw 'review diff is empty' }
if ($LASTEXITCODE -gt 1) { exit $LASTEXITCODE }
$allowed=@(
  'services/core/internal/fulfilmentwindows/policy.go',
  'services/core/internal/fulfilmentwindows/policy_test.go',
  'services/core/internal/fulfilmentwindows/testdata/v2_071_policy_cases.json'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" | Where-Object { $_ -notin $allowed })
if ($unexpected.Count -gt 0) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
```
- [ ] Run a read-only Luna `high` pass for time-zone/date correctness, exact boundary comparisons, malformed fact handling, problem precedence, release idempotence, fixture stability, and accidental dependency on wall time.
- [ ] Run an independent spec/interface pass for missing V2-071 rules, invented scope, transaction/repository leakage, and V2-003/V2-014/V2-068 assumptions.
- [ ] Confirm the deletion test: removing the rule module would duplicate these decisions in advisory/configuration and orderroot callers; no shallow adapter or one-implementation interface was added.
- [ ] Confirm `Asia/Kolkata` is loaded by name, UTC/local dates are not confused, cutoff equality rejects, pickup bypasses delivery serviceability only, and closed-store tomorrow preorder stays allowed.
- [ ] Confirm the fixture has no PII or authority-bearing tenant/customer/counter inputs.
- [ ] Record findings first with P0–P3, exact file/line, blocker class, evidence, and required invariant.
- [ ] Route every valid P0–P2 to the Plan 01 owner for RED/GREEN repair, then rerun both reviews. If one failure class repeats, update Plan 01 and add an executable invariant before another fix.

## Verification

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check $env:BASE_SHA...$env:HEAD_SHA
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: all commands exit `0`, no material finding remains, and the artifacts record:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Production remains blocked by persistence, V2-068 transaction integration, public contracts, runtime wiring, operational evidence, and Plan 13.

## Acceptance Criteria

- [ ] No P0–P2 spec, time, determinism, interface, privacy, or test finding remains.
- [ ] Fixture and Go types agree exactly.
- [ ] Plan 03 does not start before `APPROVE_SLICE_SCOPE`.
