# V2-012 Observability, Security, And Rollout Implementation Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-security`, `golang-testing`, `zapna-pii-scrubber-india`, `zapna-paise-discipline`, `verification-before-completion`, and `dispatching-parallel-agents` for the independent review surfaces. Reuse generic gates; add only V2-012 modes.

**Goal:** Add bounded telemetry, privacy/security regression gates, operator runbooks, Razorpay test-mode smoke, rollback evidence, and the production-readiness packet required for independent review.

**Bounded scope:** Operations and evidence only. This plan does not change payment/refund decisions, add provider scope, enable live mode, or self-approve production.

**Architecture:** Metrics carry bounded labels only; logs use existing scrubbers and safe codes. Generic spec-aware repository gates gain V2-012 coverage rather than parallel scripts. Smoke uses a supermarket-owned Razorpay test account and synthetic non-PII order data. Rollback disables new money operations while recovery workers and reads remain available.

**Foundation evidence:** Current metric registry contains useful V2-012 payment/refund rows plus stale transfer-reversal/settlement rows that conflict with active scope. Current gates have no complete V2-012 DB/API/observability/smoke/readiness mode. V2-001/V2-004/V2-026 still have external production-evidence blockers.

**Owning files:**

- Create `services/core/internal/storepayments/telemetry.go`
- Create `services/core/internal/storepayments/telemetry_test.go`
- Modify `specs/_metric_alert_registry.md`
- Create `infra/observability/v2-012-razorpay-payments-dashboard.grafana.json`
- Create `infra/observability/alerts/v2-012-razorpay-payments.yml`
- Create `docs/runbooks/v2-012-razorpay-payments.md`
- Create `docs/release/production-readiness/v2-012/evidence/manifest.json`
- Create `docs/release/production-readiness/v2-012/evidence/test-mode-smoke.json`
- Create `docs/release/production-readiness/v2-012/evidence/rollback-smoke.json`
- Create `docs/release/production-readiness/v2-012/evidence/security-privacy.json`
- Create `docs/release/production-readiness/v2-012/evidence/migration-verification.json`
- Create `docs/release/production-readiness/v2-012/evidence/review-continuity.md`
- Create/update `docs/release/production-readiness/v2-012/reviewer-packet.md`
- Modify `scripts/repo/db-gate.ts`
- Modify `scripts/repo/db-gate.test.mjs`
- Modify `scripts/repo/source-truth-forbidden-scope-gate.ts`
- Modify `scripts/repo/source-truth-forbidden-scope-gate.test.mjs`
- Modify `scripts/repo/observability-gate.ts`
- Modify `scripts/repo/observability-gate.test.mjs`
- Modify `tools/gate-runner/src/security-gate.mjs`
- Modify `tools/gate-runner/src/security-gate.test.mjs`
- Modify `scripts/launch/smoke.ts`
- Modify `scripts/launch/smoke.test.mjs`
- Modify `scripts/repo/production-readiness-evidence.ts`
- Modify `scripts/repo/production-readiness-evidence.test.mjs`
- Modify `scripts/repo/production-readiness-pack.ts`
- Modify `scripts/repo/production-readiness-gate.ts`
- Modify `scripts/repo/production-readiness.test.mjs`

Do not modify `package.json` or `pnpm-lock.yaml`; the required generic commands already exist.

## Published Telemetry

Use these active families:

- `payment_razorpay_provider_order_total`
- `payment_razorpay_capture_total`
- `payment_razorpay_webhook_total`
- `payment_razorpay_webhook_duplicate_total`
- `payment_razorpay_webhook_unmapped_total`
- `payment_razorpay_refund_total`
- `payment_razorpay_provider_latency_seconds`
- `payment_razorpay_unknown_state_age_seconds`
- `payment_razorpay_fact_delivery_lag_seconds`
- `payment_razorpay_refund_obligation_age_seconds`

Allowed labels are bounded `operation`, `outcome`, `state`, `mode`, and `reason` from the exact four-value set. No tenant, store, order, payment/refund ID, receipt, request ID, secret ref, customer, or free-form provider code label. Remove/tombstone active transfer, reversal, settlement, and payout metrics for V2-012.

## Task 1: Telemetry And Privacy Tests

- [ ] Emit metrics for created/unknown/captured/late-captured/manual-review, valid/invalid/duplicate/unmapped webhook, refund prepared/unknown/processed/failed, provider latency, fact lag, and obligation age.
- [ ] Add alert thresholds for unknown/manual-review age, webhook signature failures, unmapped bindings, fact lag, refund backlog, and worker lease churn.
- [ ] Extend privacy fixtures with Razorpay auth headers, signatures, raw bodies, key IDs/secrets, payment/refund IDs, notes, and customer PII; assert logs/audit/evidence reject or scrub them.
- [ ] Prove metric label cardinality and dashboard queries against the registry.

## Task 2: Runbooks And Guard/Rollback Matrix

- [ ] Document test/live credential reference provisioning, webhook binding rotation, signature failure, create/refund ambiguity, manual review, fact lag, reconciliation, key rotation, account offboarding, and escalation ownership.
- [ ] Document that Zapna never owns settlement/dispute/refund liability and never asks for supermarket secrets in tickets/logs.
- [ ] Publish the seven-guard prerequisite matrix and exact rollback order.
- [ ] Prove rollback blocks new provider orders/refund starts but keeps ingest, safe reads, reconciliation, reservations, fact dispatch, and recovery.
- [ ] Define restore from backup/point-in-time recovery checks for durable attempts, balances, receipts, and outbox facts; durable money migrations are never destructively rolled back.

## Task 3: Extend Generic Gates And Smoke

- [ ] Add V2-012 modes to the existing DB migration, forbidden-scope, observability, security, smoke, evidence-pack, and production-readiness gates.
- [ ] Make forbidden-scope fail on PhonePe runtime, Route/splits/transfers/payouts/settlement APIs, stored instruments, public generic refunds, V2-048, a second webhook ledger, float money, raw payload persistence, or app-owned secrets.
- [ ] Run test-mode smoke: provider order, callback capture, webhook-first capture, duplicate webhook, unknown-create reconciliation, four refunds, unknown-refund recovery, fact replay, and operator safe read.
- [ ] Run rollback smoke and capture before/after metrics, database facts, safe logs, owner, timestamp, commit, environment, and cleanup.
- [ ] Leave live mode off. Real live credentials, live webhook delivery, support owner, and staging evidence are blockers until independently supplied.

Run:

```powershell
function Invoke-Checked([scriptblock]$Command) {
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "native command failed with exit $LASTEXITCODE" }
}
Invoke-Checked { corepack pnpm db:migration:check --report json --spec V2-012 }
Invoke-Checked { corepack pnpm source-truth:forbidden-scope -- --spec V2-012 --report json }
Invoke-Checked { corepack pnpm repo:observability -- --spec V2-012 --report json }
Invoke-Checked { corepack pnpm repo:security -- --spec V2-012 --report json }
Invoke-Checked { corepack pnpm launch:smoke -- --spec V2-012 --window v2-012-staging-candidate-001 --env staging --mode razorpay-test-mode --actor-role role:sre_oncall --request-id req_v2_012_smoke_001 }
Invoke-Checked { corepack pnpm launch:smoke -- --spec V2-012 --window v2-012-staging-candidate-001 --env staging --mode razorpay-rollback --actor-role role:sre_oncall --request-id req_v2_012_rollback_001 }
Invoke-Checked { corepack pnpm production-readiness:pack -- --spec V2-012 --out docs/release/production-readiness/v2-012/reviewer-packet.md }
Invoke-Checked { corepack pnpm repo:production-ready -- --spec V2-012 --packet docs/release/production-readiness/v2-012/reviewer-packet.md --report json }
```

Final repository verification:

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
Invoke-Checked { corepack pnpm repo:typecheck --report json }
Invoke-Checked { corepack pnpm repo:test:unit }
Invoke-Checked { corepack pnpm repo:spec --report json }
Invoke-Checked { corepack pnpm repo:docs --report json }
Invoke-Checked { git diff --check }
```

## Task 4: Independent Review

- [ ] Ask three independent `gpt-5.6 Luna` reviewers with `xhigh` reasoning to review security/privacy/secrets, observability/operations/rollback, and completeness against the active spec/AGENTS.
- [ ] Fix all valid P0–P2 findings; rerun all applicable commands and reviews to `REVIEW_CLEAN`.
- [ ] Record every command, exit code, artifact path, unavailable command, and exact blocker in the reviewer packet.

**Acceptance criteria:** Active metrics have bounded labels; forbidden scope is gated; test-mode and rollback evidence are fresh; full repository verification passes; live mode remains off; the packet is complete enough for Plan 09 without asserting readiness.

**Dependencies and concurrency:** Requires Plan 07. This plan owns shared gates and operations files and cannot run concurrently with another branch editing them. Missing staging, credentials, owners, or trusted CI evidence is a genuine blocker and must be recorded.
