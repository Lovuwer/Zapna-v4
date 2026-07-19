# V2-003 Independent Slice And Production Gate Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether the pure V2-003 lifecycle rule slice is safe to integrate and record why the complete V2-003 product remains blocked from production readiness.

**Architecture:** Independent reviewers inspect the canonical spec, Plans 00-10, all slice diffs/reviews, and fresh verification. This plan may approve only slice scope. Complete production readiness requires later V2-068 and dependent-spec runtime evidence.

**Tech Stack:** GPT-5.6 Luna (`xhigh`), `zapna-slice-review-verdict`, Go permutation/sequence tests, repository documentation gates.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `requesting-code-review`
- `zapna-slice-review-verdict`
- `review-failure-invariants`
- `verification-before-completion`

Ponytail review confirms the final module contains only required code, no speculative abstractions/dependencies, and the fewest files needed for the declared independent slices. It must not simplify away validation, money invariants, privacy, or concurrency fixtures.

## Files

- Create: `docs/release/production-readiness/v2-003/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-003/independent-review.md`
- Create: `docs/release/production-readiness/v2-003/production-readiness-verdict.json`
- Create: `docs/release/production-readiness/v2-003/verification-commands.json`

## Required Inputs

- Canonical V2-003 spec at the Plan 00 hash.
- Plans 00-10 and every paired review with `APPROVE_SLICE_SCOPE`.
- Complete merge-base-to-head diff.
- Fresh contract, payment, picker, fulfilment, architecture, deterministic race-ordering fixture, vet, and formatting evidence.
- Explicit list of missing V2-068/V2-012/V2-016/V2-028/V2-038/V2-071/runtime evidence.

## Tasks

- [ ] Confirm every canonical spec requirement maps to implemented pure-rule behavior or one explicit later-owner gate.
- [ ] Confirm all Plan 01-10 acceptance criteria and paired review verdicts.
- [ ] Confirm no unresolved or repeated P0-P2 finding class remains.
- [ ] Confirm the focused public functions have no umbrella dispatcher, express every next-snapshot mutation, and preserve deterministic facts/decisions, terminality, paise discipline, refund-owner separation, privacy, and forbidden imports.
- [ ] Confirm changed paths are limited to `services/core/internal/orderlifecycle/**` and the declared V2-003 review artifacts.
- [ ] Run fresh pure-slice verification:

```powershell
Push-Location services/core
$unformatted = Get-ChildItem ./internal/orderlifecycle -Filter *.go |
  ForEach-Object { gofmt -l $_.FullName }
if ($unformatted) { $unformatted; Pop-Location; exit 1 }
go test ./internal/orderlifecycle -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
function Invoke-Checked {
  param([scriptblock]$Command, [string]$Label)
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "$Label failed with exit code $LASTEXITCODE" }
}
Invoke-Checked { corepack pnpm repo:typecheck --report json } "repo typecheck"
Invoke-Checked { corepack pnpm repo:test:unit --report json } "repo unit tests"
Invoke-Checked { corepack pnpm repo:spec } "spec gate"
Invoke-Checked { corepack pnpm repo:docs } "docs gate"
Invoke-Checked { git diff --check } "diff check"
```

Each command must exit 0 and receive its own evidence-ledger entry. Race-detector evidence is a named later runtime gate because the pinned Windows toolchain has `CGO_ENABLED=0`; the pure slice instead runs both deterministic race-ordering fixture permutations.

- [ ] Record every command, exit code, summary, artifact, base SHA, and head SHA.
- [ ] Run independent Luna `xhigh` reviews with bounded focuses:
  - lifecycle/state/interface completeness;
  - money/refund/race invariants;
  - privacy/security/forbidden dependencies;
  - handoff ownership and verifier completeness.
- [ ] Resolve and re-review every valid P0-P2 slice-owned finding.
- [ ] Record both verdicts:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

The production verdict is unconditionally `BLOCK_NOT_PRODUCTION_READY` for this rule-only worktree. The blocker class is `future_full_spec_gate`.

## Full-Production Unblock Conditions

The later integration program must provide all of:

- V2-068 orderroot migration, forced RLS, customer/outlet isolation, and deterministic lock-order tests;
- transaction-scoped V2-004 idempotency completion, audit, stock, window, refund obligation, timeline, outbox, and rollback evidence;
- merged V2-012/V2-016/V2-028/V2-038/V2-071 contracts and real fact application;
- V2-013 operator-board, exception-projection, and recovery-adapter evidence;
- V2-040 exactly-once invoice consumption after delivered/collected completion facts;
- V2-026 capability/object-predicate/service-identity tests;
- V2-050 route/OpenAPI/generated-client/drift/compatibility evidence;
- privacy/log/telemetry redaction evidence;
- V2-003-aware forbidden-scope, DB, security, observability, smoke, readiness-pack, and readiness-gate tooling;
- trusted staging smoke/rollback evidence;
- `go test -race` evidence from a supported CGO/Linux toolchain;
- a new independent full-scope production review.

## Acceptance Criteria

- [ ] The pure lifecycle slice has one evidence-backed slice verdict.
- [ ] Complete production readiness is not self-approved or implied.
- [ ] Every blocker has an owner and exact unblock condition.
