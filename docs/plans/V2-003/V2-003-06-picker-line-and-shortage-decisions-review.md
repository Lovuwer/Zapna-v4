# V2-003 Picker Line And Shortage Independent Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently verify first-Picked concurrency, shortage effects, fee freezing, and V2-016/V2-038/V2-068 ownership.

**Architecture:** A Luna `xhigh` reviewer evaluates Plan 05 and its fixtures without patching. It approves only the pure lifecycle slice, never picker, stock, refund, or production readiness.

**Tech Stack:** GPT-5.6 Luna (`xhigh`), `zapna-slice-review-verdict`, Go permutation/sequence tests.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `requesting-code-review`
- `zapna-slice-review-verdict`
- `zapna-paise-discipline`
- `verification-before-completion`

Apply Ponytail by flagging speculative picker/stock/refund abstractions, new dependencies, duplicated decision paths, and fixtures that do not protect a named lifecycle invariant.

## Files

- Create: `docs/release/production-readiness/v2-003/reviews/05-picking/review.md`
- Create: `docs/release/production-readiness/v2-003/reviews/05-picking/finding-resolution.json`

## Tasks

- [ ] Bind review to merge-base/head SHA and read V2-003, V2-016, V2-038, V2-068, Plans 00/01/05, and the complete diff.
- [ ] Confirm both cancellation/first-Picked permutations and deterministic next snapshots.
- [ ] Confirm unavailable lines use frozen line totals, never change delivery fee, and never rerun minimum-order eligibility.
- [ ] Confirm every Picked/Unavailable fact asserts exact line-state/revision effects, amount-due decrement when applicable, and a complete next immutable snapshot.
- [ ] Confirm V2-003 emits triggers while V2-038 decides obligation amounts and V2-068 persists effects.
- [ ] Confirm packing requires all lines terminal and at least one Picked line.
- [ ] Confirm no manual picker/rider assignment, substitution, barcode, offline, stock repository, or refund implementation appears.
- [ ] Independently run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestDecidePicker|TestDecideFirstPicked|TestDecidePartialUnavailable|TestDecideAllLinesUnavailable|TestDecidePacked|TestPickingSequences' -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Record P0-P2 findings and repeat after repairs.
- [ ] Emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

## Acceptance Criteria

- [ ] No unresolved P0-P2 slice-owned finding remains.
- [ ] Missing real lock/RLS/stock/refund integration remains a future full-spec gate.
