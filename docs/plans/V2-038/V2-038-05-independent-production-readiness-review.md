# V2-038 Independent Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether the implemented V2-038 narrow-refund scope is safe to merge and operate, without allowing slice-local success or test-mode evidence to imply production readiness.

**Architecture:** Reviewers are read-only. They evaluate the merged V2-038 policy, V2-068 obligation transaction, V2-012 provider execution, shared runtime wiring, fresh verification artifacts, and operational evidence as one declared scope. They return findings plus the repository-required binary production verdict.

**Tech Stack:** Repository gates, Go/Postgres/RLS/race evidence, Razorpay test/live evidence, observability/rollback artifacts, GPT-5.6 Luna independent review.

---

## Required Skills

- `zapna-slice-review-verdict`
- `dispatching-parallel-agents`
- `code-review`
- `codebase-design`
- `verification-before-completion`
- `review-failure-invariants` only when the same material failure class recurs
- `receiving-code-review` for implementers evaluating findings before repair
- `systematic-debugging` and TDD for every repair
- `ponytail:ponytail` (`full`) so repairs remain scoped and do not add speculative platforms

## Owned Review Artifacts

Reviewers may create only:

- `docs/release/production-readiness/v2-038/reviewer-packet.md`
- `docs/release/production-readiness/v2-038/verification-commands.json`
- `docs/release/production-readiness/v2-038/reviews/policy-review.md`
- `docs/release/production-readiness/v2-038/reviews/orderroot-review.md`
- `docs/release/production-readiness/v2-038/reviews/storepayments-review.md`
- `docs/release/production-readiness/v2-038/reviews/runtime-review.md`
- `docs/release/production-readiness/v2-038/final-verdict.md`

Reviewers do not edit production code, migrations, tests, plans, fixtures, gates, or runtime configuration.

## Entry Criteria

- [ ] Plans 01–04 each have a fresh `APPROVE_SLICE_SCOPE` verdict from an independent reviewer.
- [ ] All reviewed commits are merged into one clean review worktree based on the intended merge target.
- [ ] The exact target specs and Plan 00 are unchanged or changes have been reconciled and re-reviewed.
- [ ] No implementation imports an unmerged worktree or donor fixture.
- [ ] V2-068 owns `payment_refundable_balance` and immutable obligations; V2-012 uses order-root commands rather than direct balance mutation.
- [ ] The V2-068 additive migration is exactly
  `202607210068_v2_068_refund_obligations.sql`; the accepted V2-012 plan has one
  centrally recorded additive identifier; no V2-038 migration exists and no
  applied base migration was edited.
- [ ] Postgres tests used a non-superuser, non-`BYPASSRLS` role.
- [ ] Linux/CGO race evidence exists for concurrent allocation, reservation, fact application, and worker claims.
- [ ] Razorpay test-mode evidence exists; live enablement evidence is present or explicitly blocks the final verdict.
- [ ] Trusted staging telemetry, alert, rollback, and operator ownership artifacts are present.

Missing entry evidence produces `BLOCK_NOT_PRODUCTION_READY`; it is never waived or inferred.

### Task 1: Freeze the review inputs

- [ ] Record:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git status --short
git rev-parse HEAD
git merge-base HEAD main
git diff --name-status main...HEAD
git log --oneline --decorate main..HEAD
Get-FileHash -Algorithm SHA256 `
  docs/specs/V2-038-post-delivery-returns-and-refunds.md, `
  docs/specs/V2-012-razorpay-full-integration.md, `
  docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md
```

- [ ] Verify the diff contains only paths owned by Plans 01–04 plus review artifacts.
- [ ] Reject any unexpected V2-048, PhonePe, broad returns, wallet/store-credit, 3PL, POS/ERP, public refund route, second webhook ledger, second outbox, or generated-client surface.

### Task 2: Run fresh verification

- [ ] Run and record every command, exit code, pass/fail count, and artifact path:

`verification-commands.json` has exactly:

```json
{
  "schema_version": 1,
  "reviewed_head_sha": "git-rev-parse-output",
  "commands": [
    {
      "command": "literal command",
      "exit_code": 0,
      "passed": 0,
      "failed": 0,
      "skipped": 0,
      "artifact_paths": []
    }
  ],
  "blocked_evidence": []
}
```

Replace the descriptive SHA value with the captured 40-hex output. Validate the
file by unmarshalling it in the repository's documentation gate; never record
environment values, credentials, raw provider bodies, or customer data.

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
corepack enable
corepack pnpm install --frozen-lockfile
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw "BLOCKED: ZAPNA_TEST_DATABASE_URL is required" }
Push-Location services/core
go test ./internal/refundintents -count=1
go test ./internal/orderroot ./internal/storepayments ./internal/jobs ./internal/observability ./cmd/core -count=1
go test ./... -count=1
go vet ./...
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json
corepack pnpm api:check-drift --report json --spec V2-038
corepack pnpm repo:spec
corepack pnpm repo:docs
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm repo:security -- --spec V2-038 --report json
corepack pnpm repo:observability -- --spec V2-038 --report json
git diff --check
```

- [ ] Run on Linux with CGO enabled:

```bash
cd services/core
go test -race ./internal/orderroot ./internal/storepayments ./internal/jobs -count=1
```

- [ ] Treat skipped Postgres/RLS tests, unavailable Docker, missing provider credentials, missing staging artifacts, or missing race support as blockers.

### Task 3: Independent bounded reviews

Dispatch independent GPT-5.6 Luna reviewers at `xhigh` with no session history and these exact surfaces:

1. Policy reviewer:
   - exact four reasons;
   - paise arithmetic and overflow;
   - final-line precedence;
   - line identity;
   - COD/no-capture/no-failed-delivery behavior;
   - no provider-state influence or forbidden dependency.
2. Order-root reviewer:
   - global lock order;
   - idempotency begin/complete in one transaction;
   - RLS and tenant derivation;
   - unique identity and money constraints;
   - transition/obligation rollback;
   - concurrent cross-reason partition;
   - reserve/outcome exact-once behavior.
3. Store-payments reviewer:
   - store credential/payment isolation;
   - prepared-before-submit and provider-outside-transaction;
   - Razorpay idempotency/body stability;
   - unknown versus verified failure;
   - existing receipt/outbox reuse;
   - raw payload/PII/secret exclusion.
4. Runtime reviewer:
   - durable work source and one worker;
   - retry/dead-letter/recovery behavior;
   - rollback preserving existing work;
   - telemetry label/cardinality/privacy;
   - failed-delivery review/no-stock-restore proof;
   - no public/generated contract.

Each review uses the `zapna-slice-review-verdict` output shape and classifies each finding:

```text
slice_owned
inherited_global
external_evidence
future_full_spec_gate
```

### Task 4: Review failure and recovery invariants

- [ ] Confirm executable evidence for:
  - duplicate/concurrent cross-reason allocation;
  - capture/cancel/expiry/first-Picked race outcomes;
  - transition or obligation insert failure rollback;
  - prepared attempt crash before reservation;
  - crash after reservation before provider submission;
  - provider timeout/unknown reconciliation;
  - verified failure same-amount retry;
  - duplicate webhook;
  - crash before provider-fact acknowledgement;
  - COD/pay-at-pickup provider exclusion;
  - failed delivery operator review and no automatic stock restore;
  - disabling new submissions while preserving recovery.
- [ ] If the same material failure class occurs twice, use `review-failure-invariants`: fix the owning plan/invariant, add a failing test, and only then repair code.

### Task 5: Repair loop

For each valid P0–P2:

1. Independent reviewer records the finding with exact file/line and failure class.
2. Implementer uses `receiving-code-review` to confirm it is valid and in scope.
3. Implementer reproduces it with a failing test.
4. Implementer makes one minimum Ponytail repair in the owning worktree.
5. Implementer reruns that slice's full verification.
6. A fresh independent reviewer re-reviews the new diff.
7. Repeat until no valid material finding remains.

Do not chase stylistic nits or use a review finding to add deferred platform scope.

### Task 6: Operational readiness decision

- [ ] Confirm:
  - supermarket/store credential owner and rotation;
  - webhook binding and secret rotation/replay behavior;
  - unknown-attempt reconciliation owner and alert;
  - oldest outstanding obligation/unknown attempt alert thresholds;
  - provider outage and database outage runbooks;
  - rollback guard ownership;
  - operator review ownership for failed delivery;
  - safe customer/operator status projections;
  - audit and privacy ownership;
  - test-mode and live-mode separation;
  - backup/restore evidence for obligations, attempts, balances, receipts, and facts.
- [ ] Any missing owner, runbook, dashboard/alert export, live credential isolation proof, rollback drill, or staging evidence is `BLOCK_NOT_PRODUCTION_READY`.

### Task 7: Emit the final verdict

`final-verdict.md` must lead with findings. If none, say:

```text
Findings
- No unresolved P0-P2 findings.
```

Then emit exactly one:

```text
APPROVE_PRODUCTION_READY
```

or:

```text
BLOCK_NOT_PRODUCTION_READY
```

Conditional approval counts as `BLOCK_NOT_PRODUCTION_READY`.

The final report also includes:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: APPROVE_PRODUCTION_READY | BLOCK_NOT_PRODUCTION_READY
reviewed_head_sha: output captured from `git rev-parse HEAD`
reviewed_spec_sha256: output captured from `Get-FileHash -Algorithm SHA256 docs/specs/V2-038-post-delivery-returns-and-refunds.md`
verification_artifact: docs/release/production-readiness/v2-038/verification-commands.json
```

### Task 8: Commit review artifacts only

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git status --short
git add docs/release/production-readiness/v2-038
git diff --cached --check
git commit -m "docs(v2-038): record independent readiness verdict"
```

Expected: the commit contains no production code, migration, fixture, or test edit.

## Acceptance Criteria

- [ ] Every V2-038 requirement maps to reviewed implementation and fresh evidence.
- [ ] No unresolved P0–P2 finding remains for an approval.
- [ ] Security, privacy, rollback, observability, ownership, failure, retry, RLS, idempotency, and transaction behavior are independently reviewed.
- [ ] No test skip or external-evidence absence is converted into a pass.
- [ ] Only the two allowed verdicts are used.
- [ ] Implementation agents do not self-approve production readiness.
