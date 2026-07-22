# V2-003 Payment, Refund, Expiry, And Cancellation Independent Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently verify payment, refund projection, expiry, cancellation, late-capture, and race decisions without approving provider or order-root behavior.

**Architecture:** A Luna `xhigh` reviewer evaluates Plan 03 against V2-003, V2-012, V2-038, and the accepted Plan 01 interface. The reviewer remains read-only and treats full transaction/provider evidence as future gates.

**Tech Stack:** GPT-5.6 Luna (`xhigh`), `zapna-slice-review-verdict`, Go tests, JSON fixtures.

---

## Files

- Create: `docs/release/production-readiness/v2-003/reviews/03-payment/review.md`
- Create: `docs/release/production-readiness/v2-003/reviews/03-payment/finding-resolution.json`

## Required Skills

- `ponytail:ponytail` (`full`)
- `requesting-code-review`
- `zapna-slice-review-verdict`
- `zapna-paise-discipline`
- `verification-before-completion`

The reviewer must reject provider abstractions, local retry/idempotency machinery, duplicate refund arithmetic, configurable expiry, or any helper that does not remove repeated required logic.

## Tasks

- [ ] Bind review to merge-base/head SHA and read the complete Plan 03 diff.
- [ ] Confirm every paise field is integer and the module never calculates V2-038 obligation amounts.
- [ ] Confirm capture/failure/refund facts require verified V2-012 metadata and no raw provider payload.
- [ ] Confirm every capture/failure/refund fact asserts exact payment, captured-paise, or refund-state effects and a complete next immutable snapshot.
- [ ] Confirm expiry is exactly ten minutes from persisted admission expiry and uses the supplied server timestamp.
- [ ] Confirm both capture/expiry and cancel/first-Picked orderings are tested.
- [ ] Confirm terminal states absorb delayed facts except the allowed late-capture refund trigger.
- [ ] Confirm replay cannot emit duplicate effects and orderroot idempotency remains the authority.
- [ ] Independently run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestDecideCapture|TestDecideRefund|TestDecidePaymentExpiry|TestDecideCustomerCancellation|TestPaymentCancellationSequences' -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Write P0-P2 findings first with blocker class and exact repair.
- [ ] Emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

- [ ] Repeat after verified repairs until no valid P0-P2 finding remains.

## Acceptance Criteria

- [ ] Money, race, replay, terminality, and authority separation are review-clean.
- [ ] Missing real Razorpay, Postgres, RLS, or orderroot evidence is classified `future_full_spec_gate`.
