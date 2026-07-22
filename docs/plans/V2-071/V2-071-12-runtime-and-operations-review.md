# V2-071 Runtime And Operations Independent Review Plan

> **Reviewer mode:** Read-only independent GPT-5.6 Luna, reasoning `xhigh`; use `zapna-slice-review-verdict`.

**Goal:** Decide whether Plan 11 safely exposes the already-reviewed business contracts and has sufficient operational evidence for final review.

## Inputs And Skills

Read AGENTS, V2-071, Plans 00/11, all prior review verdicts, merged diff, route records, runtime wiring, security/observability reports, runbook, rollback transcript, and staging smoke evidence. Use `code-review`, `codebase-design`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, and `review-failure-invariants` on repetition.

Review only Plan 11's shared runtime/gate/evidence reservation; product, orderroot, migration, API source/generated client, and SQLC paths must be absent. V2-004/V2-026/V2-050 and all merged slice contracts own the inputs; V2-048 remains forbidden. Write evidence only to `docs/release/production-readiness/v2-071/reviews/11-runtime/{review.md,finding-resolution.json,verification-commands.json}`.

Set `BASE_SHA` to the integration base immediately before Plan 11, `REVIEWED_CHECKOUT_SHA` to the verified runtime implementation commit, and `HEAD_SHA` to the final evidence candidate. Require/verify all three. Prove base is an ancestor of reviewed checkout, reviewed checkout is an ancestor of head, implementation diff uses the runtime manifest, and reviewed-to-head diff uses only immutable evidence files.

```powershell
if ([string]::IsNullOrWhiteSpace($env:BASE_SHA) -or [string]::IsNullOrWhiteSpace($env:REVIEWED_CHECKOUT_SHA) -or [string]::IsNullOrWhiteSpace($env:HEAD_SHA)) { throw 'BASE_SHA, REVIEWED_CHECKOUT_SHA, and HEAD_SHA are required' }
git rev-parse --verify "$env:BASE_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:REVIEWED_CHECKOUT_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:HEAD_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git merge-base --is-ancestor $env:BASE_SHA $env:REVIEWED_CHECKOUT_SHA; if ($LASTEXITCODE -ne 0) { throw 'reviewed checkout is not based on BASE_SHA' }
git merge-base --is-ancestor $env:REVIEWED_CHECKOUT_SHA $env:HEAD_SHA; if ($LASTEXITCODE -ne 0) { throw 'candidate does not descend from reviewed checkout' }
git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"
if ($LASTEXITCODE -eq 0) { throw 'review diff is empty' }
if ($LASTEXITCODE -gt 1) { exit $LASTEXITCODE }
$allowed=@(
  'services/core/cmd/core/main.go','services/core/cmd/core/main_test.go',
  'services/core/cmd/core/fulfilment_windows_runtime.go','services/core/cmd/core/fulfilment_windows_runtime_test.go',
  'services/core/internal/httpserver/listener_router.go','services/core/internal/httpserver/route_authorization.go',
  'services/core/internal/httpserver/route_controls.go','services/core/internal/httpserver/fulfilment_windows_route_test.go',
  'services/core/internal/api/problem.go','services/core/internal/api/problem_test.go',
  'services/core/internal/authz/capability.go','services/core/internal/authz/capability_test.go',
  'services/core/internal/ratelimit/policy.go','services/core/internal/ratelimit/ratelimit_test.go',
  'services/core/internal/observability/fulfilment_windows.go','services/core/internal/observability/fulfilment_windows_test.go',
  'scripts/launch/smoke.ts','scripts/launch/smoke.test.mjs',
  'scripts/repo/observability-gate.ts','scripts/repo/observability-gate.test.mjs',
  'tools/gate-runner/src/security-gate.mjs','tools/gate-runner/src/security-gate.test.mjs',
  'tools/gate-runner/src/security-cli.mjs',
  'scripts/repo/production-readiness-pack.ts','scripts/repo/production-readiness-gate.ts',
  'scripts/repo/production-readiness.test.mjs','scripts/repo/production-readiness-evidence.ts',
  'scripts/repo/production-readiness-evidence.test.mjs',
  'scripts/repo/fixtures/v2-071-runtime-verification.commands.json',
  'docs/release/production-readiness/v2-071/runbook.md',
  'docs/release/production-readiness/v2-071/rollback-drill.md',
  'docs/release/production-readiness/v2-071/observability-dashboard.json',
  'docs/release/production-readiness/v2-071/alert-rules.yaml',
  'docs/release/production-readiness/v2-071/evidence/verification-commands.json',
  'docs/release/production-readiness/v2-071/evidence/observability-gate.json',
  'docs/release/production-readiness/v2-071/evidence/security-gate.json',
  'docs/release/production-readiness/v2-071/evidence/last-capacity.v2-071-staging-candidate-001.json',
  'docs/release/production-readiness/v2-071/evidence/rollback.v2-071-staging-candidate-001.json'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" | Where-Object { $_ -notin $allowed })
if ($unexpected.Count -gt 0) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
```

## Review Checklist

- [ ] Exactly five canonical routes are wired; no hold route or hidden business decision exists.
- [ ] Four capabilities enforce role/object/outlet/tenant boundaries; missing mappings fail closed; no invented step-up.
- [ ] Ten problems, five rates, two audit events, two idempotency scopes, and three guards match Plan 00.
- [ ] Guards are local (not V2-048) and cannot block accepted-booking read/legal release/recovery.
- [ ] Mutation audit/idempotency shares the business transaction and replay is exact.
- [ ] Six metrics use bounded labels; logs/traces/audit/problems/evidence contain no PII/raw key.
- [ ] Alert/runbook covers materialization, capacity invariant, rejection anomaly, release, idempotency/audit, owner/escalation.
- [ ] Staging last-capacity and rollback drills are fresh, synthetic, reproducible, and show no counter drift.
- [ ] V2-071 gates select V2-071 and fail closed; unit/integration/race/security/observability/typecheck/smoke evidence has no unexplained skips.
- [ ] Runtime diff does not edit contract/product/orderroot/migration/generated/SQLC ownership or add worker/cache/client/authority.

## Verdict Loop

- [ ] Findings first with P0-P3, exact file/line or artifact, evidence, failure class, invariant, and owner.
- [ ] Emit `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE`.
- [ ] Emit `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; final approval belongs only to Plan 13.
- [ ] Conditional approval blocks. Valid P0-P2 requires RED test/drill, smallest owner-correct fix, fresh full evidence, and new independent xhigh review.
- [ ] Repeated class invokes `review-failure-invariants`.

## Fresh Verification

Validate candidate evidence read-only. Never rerun a command with an output path inside the committed candidate. Run the typed manifest into an external reviewer directory, then let the review-evidence recorder hash those temporary artifacts into the review-owned ledger:

```powershell
$reviewTemp=Join-Path $env:TEMP "v2-071-runtime-review-$($env:HEAD_SHA)"
New-Item -ItemType Directory -Force -Path $reviewTemp | Out-Null
node --experimental-strip-types scripts/repo/production-readiness-evidence.ts validate --spec V2-071 --reviewed-checkout-sha $env:REVIEWED_CHECKOUT_SHA --input docs/release/production-readiness/v2-071/evidence/verification-commands.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
node --experimental-strip-types scripts/repo/production-readiness-evidence.ts run-manifest --spec V2-071 --reviewed-checkout-sha $env:HEAD_SHA --manifest scripts/repo/fixtures/v2-071-runtime-verification.commands.json --artifact-root $reviewTemp --out (Join-Path $reviewTemp 'verification-commands.json')
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm production-readiness:pack -- --spec V2-071 --out (Join-Path $reviewTemp 'reviewer-packet.md')
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check $env:BASE_SHA...$env:HEAD_SHA
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ((git status --short).Count -ne 0) { throw 'read-only reviewer dirtied the candidate worktree' }
```

Expected: every local and staging command exits `0`, V2-071-specific committed and fresh reviewer artifacts exist, the packet does not fall back to V2-001, and the candidate worktree remains byte-clean. The evidence recorder writes only `docs/release/production-readiness/v2-071/reviews/11-runtime/{review.md,finding-resolution.json,verification-commands.json}` after review, with hashes/paths for `$reviewTemp`; it never overwrites candidate evidence. Any unavailable staging/role/dashboard is a block.

The review also runs `production-readiness-evidence.ts validate` against `REVIEWED_CHECKOUT_SHA` and asks the pack/gate to verify the evidence-only descendant diff and hashes at `HEAD_SHA`. Evidence bound only to the self-referential final commit is invalid.

**Pass condition:** explicit `APPROVE_SLICE_SCOPE`, no valid P0-P2, and complete evidence links. This only opens Plan 13.
