# V2-012 Independent Production-Readiness Review Plan

> **For agentic workers:** Use `using-git-worktrees`, `dispatching-parallel-agents`, `ponytail:ponytail`, `codebase-design`, `code-review`, `review-failure-invariants`, `golang-security`, `zapna-with-tenant`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `verification-before-completion`, and `zapna-slice-review-verdict`. Reviewers do not implement feature scope or conditionally approve.

**Goal:** Obtain an independent, evidence-backed verdict for the declared one-supermarket Razorpay test/live scope after all implementation plans and foundation dependencies are merged and verified.

**Bounded scope:** Review and blocker correction only. This plan does not broaden the feature, enable live mode automatically, or treat local success as production evidence.

**Architecture:** Review one deep `storepayments` module; V2-004 receipt/idempotency/tenant foundations; V2-026 auth/audit; V2-050 contract machinery; V2-068 sole order transaction; V2-038 immutable eligibility; provider calls outside transactions; verified captured facts and narrow refunds only.

**Current planning-time blockers:** V2-003 is unmerged/partially implemented; V2-038 is an untracked draft that currently duplicates V2-012 refund-worker/runtime ownership; V2-068 has no plan/worktree/runtime and two draft migration identifiers conflict; V2-001/V2-004/V2-026 retain production-evidence blockers; and no live supermarket Razorpay credential/webhook evidence exists. Plan 09 must remain blocked until those facts change and fresh evidence is attached.

**Review-owned files:**

- Review `docs/release/production-readiness/v2-012/reviewer-packet.md`
- Create `docs/release/production-readiness/v2-012/reviews/schema-money-verdict.md`
- Create `docs/release/production-readiness/v2-012/reviews/security-webhook-verdict.md`
- Create `docs/release/production-readiness/v2-012/reviews/architecture-runtime-verdict.md`
- Create `docs/release/production-readiness/v2-012/reviews/operations-release-verdict.md`
- Create `docs/release/production-readiness/v2-012/reviews/final-verdict.md`

No production code may be edited in the review worktree. Valid findings return to the owning implementation plan/worktree, are fixed there, reverified, merged, and then reviewed again from a fresh main.

## Task 1: Evidence Admissibility

- [ ] Confirm exact commit, clean worktree, migration order, generated drift, environment, credential mode, actor, request IDs, timestamps, owners, and artifact hashes.
- [ ] Reject screenshots, copied prior output, local mocks presented as staging, missing DSN, missing commands/exits, conditional passes, or evidence from an unmerged commit.
- [ ] Confirm independent Luna reviews for Plans 01–08 have no open P0–P2 finding.
- [ ] Confirm V2-001/V2-004/V2-026/V2-003/V2-038/V2-050/V2-068 prerequisites are merged and their declared blockers resolved.

## Task 2: Parallel Independent Reviews

- [ ] Assign `gpt-5.6 Luna`, reasoning `xhigh`, to schema/RLS/money: lock ordering, paise arithmetic, balance allocation/reservation, migration rollback, concurrency, idempotency, and duplicate provider outcomes.
- [ ] Assign a separate `gpt-5.6 Luna`, reasoning `xhigh`, to security/webhooks/privacy: tenant resolution, raw-body/signatures, credential references, authz, safe errors, audit/log/metric redaction, and replay.
- [ ] Assign a separate `gpt-5.6 Luna`, reasoning `xhigh`, to architecture/runtime: deep-module ownership, orderroot/refund policy boundaries, provider transaction seams, crash recovery, workers, generated contracts, and forbidden dependencies.
- [ ] Assign a separate `gpt-5.6 Luna`, reasoning `xhigh`, to operations/release: test/live isolation, alarms, reconciliation, rollback, backup/restore, on-call ownership, staging smoke, and support/dispute boundaries.
- [ ] Require each reviewer to return findings with severity, exact file/line/evidence, violated spec clause, and reproduction command, followed by `REVIEW_CLEAN` only when no material finding remains.

## Task 3: Correct And Repeat

- [ ] Route each valid P0–P2 finding to its owning plan/worktree; do not patch around it in integration/review.
- [ ] Rerun the owning plan verification, full repository verification, affected smoke/rollback, and all materially affected independent reviews.
- [ ] Do not chase stylistic nits or add speculative abstractions.
- [ ] Repeat until all four surfaces are clean or a genuine blocker remains.

## Task 4: Final Verdict

Run fresh:

```powershell
Push-Location services/core
go test ./... -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
function Invoke-Checked([scriptblock]$Command) {
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "native command failed with exit $LASTEXITCODE" }
}
Invoke-Checked { corepack pnpm db:migration:check --report json --spec V2-012 }
Invoke-Checked { corepack pnpm api:check-drift --report json --spec V2-012 }
Invoke-Checked { corepack pnpm repo:typecheck --report json }
Invoke-Checked { corepack pnpm repo:test:unit }
Invoke-Checked { corepack pnpm repo:spec --report json }
Invoke-Checked { corepack pnpm repo:docs --report json }
Invoke-Checked { corepack pnpm source-truth:forbidden-scope -- --spec V2-012 --report json }
Invoke-Checked { corepack pnpm repo:observability -- --spec V2-012 --report json }
Invoke-Checked { corepack pnpm repo:security -- --spec V2-012 --report json }
Invoke-Checked { corepack pnpm repo:production-ready -- --spec V2-012 --packet docs/release/production-readiness/v2-012/reviewer-packet.md --report json }
Invoke-Checked { git diff --check }
Invoke-Checked { git status --short }
```

The independent final reviewer must write both verdict fields:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: APPROVE_PRODUCTION_READY | BLOCK_NOT_PRODUCTION_READY
```

The production-readiness field may contain exactly one of:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

Conditional approval is `BLOCK_NOT_PRODUCTION_READY`. Production readiness applies only to the declared one-supermarket Razorpay scope and never transfers settlement/dispute/refund liability to Zapna.

**Acceptance criteria:** Every required command exits `0`; all required artifacts are fresh and attributable; four independent reviews are clean; no genuine blocker remains; both exact verdict fields are recorded. Otherwise the production verdict is `BLOCK_NOT_PRODUCTION_READY`; any unresolved slice-owned defect also makes the slice verdict `BLOCK_SLICE_SCOPE`.

**Dependencies and concurrency:** The four review surfaces may run concurrently after Plan 08. Final verdict waits for all four. No implementation plan may self-approve.
