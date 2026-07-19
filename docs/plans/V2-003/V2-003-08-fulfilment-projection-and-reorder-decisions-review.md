# V2-003 Fulfilment, Projection, And Reorder Independent Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently verify fulfilment mapping, customer privacy, completion facts, and fresh-cart reorder eligibility without importing downstream authorities.

**Architecture:** A Luna `high` reviewer evaluates Plan 07 and its fixtures. It is read-only and classifies missing runtime/API evidence as a future full-spec gate.

**Tech Stack:** GPT-5.6 Luna (`high`), `zapna-slice-review-verdict`, Go permutation/sequence tests.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `requesting-code-review`
- `zapna-slice-review-verdict`
- `zapna-pii-scrubber-india`
- `verification-before-completion`

The reviewer must flag duplicate task/invoice/cart modules, presentation abstractions, new dependencies, and projection fields not required by the customer contract.

## Files

- Create: `docs/release/production-readiness/v2-003/reviews/07-fulfilment/review.md`
- Create: `docs/release/production-readiness/v2-003/reviews/07-fulfilment/finding-resolution.json`

## Tasks

- [ ] Bind the review to merge-base/head SHA and read V2-003, V2-016, V2-028, V2-040, Plans 00/01/07, and the complete diff.
- [ ] Confirm every delivery/pickup transition, prerequisite, terminal state, and invalid transition.
- [ ] Confirm COD custody remains V2-028 authority and failed-return sellable disposition does not reopen the order.
- [ ] Confirm COD collection and pickup payment receipt assert exact timestamp effects and complete next immutable snapshots.
- [ ] Confirm return disposition/recovery remains wholly V2-028-owned and is not accepted as a V2-003 terminal mutation.
- [ ] Confirm customer projections omit address, phone, provider, staff, picker, rider, audit, and internal reason facts.
- [ ] Confirm refund projection does not replace canonical order state.
- [ ] Confirm reorder emits only a source reference and never copies an old quote.
- [ ] Confirm completion facts are stable but contain no invoice implementation.
- [ ] Independently run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestDecideDelivery|TestDecidePickup|TestCustomerProjection|TestReorderEligibility|TestFulfilmentFixtures' -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Record and resolve every P0-P2 finding.
- [ ] Emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

## Acceptance Criteria

- [ ] No unresolved slice-owned P0-P2 finding remains.
- [ ] V2-016/V2-028/V2-040/V2-068 authorities remain separate.
- [ ] Missing runtime/API/app evidence is not misreported as slice completion.
