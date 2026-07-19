# V2-003 Lifecycle Contract Independent Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently verify that Plan 01 publishes a complete, deep, data-only lifecycle interface without stealing V2-004/V2-026/V2-038/V2-050/V2-068 authority.

**Architecture:** A read-only `gpt-5.6 Luna` reviewer evaluates the Plan 01 diff, canonical spec, interface invariants, and fresh verification. The reviewer writes findings and verdict evidence only; repairs remain with the Plan 01 implementation owner.

**Tech Stack:** GPT-5.6 Luna (`high`), `zapna-slice-review-verdict`, Git diff, Go test evidence.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `requesting-code-review`
- `zapna-slice-review-verdict`
- `verification-before-completion`
- `codebase-design`

The reviewer must flag speculative abstractions, duplicate helpers, new dependencies, one-implementation interfaces, and files or exported fields not required by a named V2-003 behavior.

## Files

- Create: `docs/release/production-readiness/v2-003/reviews/01-contract/review.md`
- Create: `docs/release/production-readiness/v2-003/reviews/01-contract/finding-resolution.json`

## Tasks

- [ ] Record the merge-base and Plan 01 head SHA.
- [ ] Read `AGENTS.md`, the canonical V2-003 spec, Plan 00, Plan 01, and the complete diff.
- [ ] Confirm every exported field is required by a declared caller and no field exposes a transaction, repository, query, lock, tenant selector, secret, raw provider payload, phone, or address.
- [ ] Confirm the seven focused functions are the complete behavior/projection interface and no umbrella command, dispatcher, registry, factory, or interface was introduced.
- [ ] Confirm all state strings, terminality, fact metadata, effect names, problem codes, and guards exactly match Plans 00-01.
- [ ] Confirm V2-038 owns refund eligibility/allocation and V2-068 owns all effect persistence.
- [ ] Confirm expected-version/idempotency/auth are caller prerequisites rather than duplicate local authorities.
- [ ] Review the fresh verification JSON and independently rerun:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Write findings first, ordered P0-P2, with file/line, blocker class, evidence, and exact required repair.
- [ ] Emit both verdicts:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

- [ ] If any valid P0-P2 finding exists, keep `BLOCK_SLICE_SCOPE`; route findings to the Plan 01 owner, verify the repair, and repeat this review with a new head SHA.
- [ ] Commit review artifacts only after `APPROVE_SLICE_SCOPE`.

## Acceptance Criteria

- [ ] No unresolved P0-P2 slice-owned finding remains.
- [ ] Review evidence is bound to exact SHAs and fresh commands.
- [ ] Production readiness remains blocked as a future V2-068/full-spec gate.
