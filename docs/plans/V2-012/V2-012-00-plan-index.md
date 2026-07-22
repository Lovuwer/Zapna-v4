# V2-012 Razorpay Payments And Narrow Refunds Plan Index

> **For agentic workers:** Use Superpowers `executing-plans` and `test-driven-development` to execute one numbered plan at a time. Use `ponytail:ponytail` before each task and in every review to keep the solution inside the existing V2-004/V2-026/V2-050 foundations. Never add a second payment authority, webhook ledger, order transaction, refund policy engine, feature-flag framework, generated client, or provider abstraction.

**Goal:** Deliver an executable, independently reviewable implementation sequence for the active V2-012 Razorpay pilot without claiming that the feature is implemented or production-ready.

**Architecture:** `services/core/internal/storepayments` is the single deep provider-execution module. It owns Razorpay attempts, verified provider outcomes, and payment fact delivery. V2-068 `orderroot` remains the only order mutation authority and owns `refund_obligation`, `payment_refundable_balance`, reservation, and every balance mutation; V2-038 remains the pure refund-eligibility authority; V2-004 remains the tenant/RLS/idempotency/webhook-receipt foundation; V2-026 owns capabilities, audit, and step-up; V2-050 owns route/OpenAPI/generated-client machinery. Provider HTTP calls always occur outside database transactions.

**Tech Stack:** Go 1.26, standard-library `net/http`, `crypto/hmac`, `crypto/sha256`, `encoding/json`, pgx v5/PostgreSQL, Huma/chi, existing TypeScript OpenAPI generation, Node's built-in test runner, Go tests, and existing repository gates. No Razorpay SDK or new runtime dependency is required.

## Source Authority And Current Evidence

Read in this order before execution:

1. `docs/specs/V2-012-razorpay-full-integration.md` — active July 19 specification.
2. `docs/specs/00-phase1-workflow-map.md`.
3. `docs/agent-guides/v2-foundation-spec-usage.md`.
4. `docs/plans/phase1-architecture-hardening/00-plan-index.md`.
5. Merged contracts for V2-003, V2-038, and V2-068.

The following are not implementation authority:

- `docs/specs/V2-012-phonepe-payment-gateway-integration.md` is a retirement tombstone.
- `specs/V2-012-razorpay-full-integration.md` is an older supplemental contract with forbidden settlements, transfers, and broader route scope.
- V2-048 flags, rollout APIs, SDKs, and kill switches are forbidden dependencies for Phase 1.
- An unmerged worktree is evidence only. Its Go packages, migrations, fixtures, and contract names are forbidden until merged.

Repository inspection at planning time found V2-004 `db.WithTenant`, durable idempotency, `api_webhook_receipt`, bounded webhook body capture, replay/dead-letter support, and `jobs.RunWorkerUnit`. It found no production `storepayments`, Razorpay client, payment/refund tables, payment routes, orderroot adapter, refund executor, payment fact outbox, or generated payment client. V2-003 has an unmerged, partially implemented first contract slice on `codex/v2-003-plans`; V2-038 has an untracked, incomplete draft plan set and no runtime; V2-068 has no worktree, plan, or runtime. Their exact worktree commits can move while planning continues, so execution must re-inspect them. None is implementation authority until merged and independently reviewed.

## Foundation Ownership And Forbidden Dependencies

| Concern | Owning foundation | V2-012 rule |
|---|---|---|
| Repo/release workflow | V2-001 | Reuse commands and evidence layout; add no product behavior there. |
| Order state and expiry | V2-003 via V2-068 | Consume the merged contract; do not mutate orders directly. |
| API/Postgres/RLS/idempotency/webhook receipt/workers | V2-004 | Extend its seams; never add a second receipt or tenant authority. |
| Authz/audit/step-up | V2-026 | Publish only required capabilities and reuse audit redaction. |
| Refund eligibility and amount | V2-038 | Execute immutable obligations; never recalculate policy. |
| Route/OpenAPI/generated clients | V2-050 | Update shared artifacts only in Plan 06. |
| Order transaction and refund obligations | V2-068 | Apply facts through orderroot; never create a competing transaction. |

Forbidden scope includes PhonePe, settlements, transfers, split payments, stored instruments, payment links, QR flows, Razorpay processing for cash-on-delivery/pay-at-pickup, generic public refunds, V2-048, live POS/ERP adapters, Frappe, and mobile checkout UI. COD and pay-at-pickup bypass are required and return `payment_not_required`; V2-010 owns the eventual Expo/Razorpay checkout UI and must consume the generated V2-012 client after Plan 06.

## Published Contract Ledger

### Routes

Exactly these five routes may be published:

- `POST /v1/customer/orders/{order_id}/payments/razorpay-order`
- `POST /v1/customer/orders/{order_id}/payments/razorpay-callback`
- `POST /v1/webhooks/razorpay/{store_webhook_binding}`
- `GET /v1/customer/orders/{order_id}/payment`
- `GET /v1/operator/orders/{order_id}/payment`

There is no public generic refund endpoint. Refund execution is a private worker command over a committed `refund_obligation`.

### Commands, Facts, And Idempotency Identities

| Name | Producer | Consumer | Durable identity |
|---|---|---|---|
| `storepayments.provider_order.create` | customer route | storepayments | tenant + order ID |
| `storepayments.provider_config.activate` | private step-up operator command | storepayments | tenant + store + environment + config version |
| `storepayments.callback.verify` | customer route | storepayments | account + provider order + provider payment |
| `storepayments.webhook.apply` | V2-004 verified receipt | storepayments | receipt ID |
| `storepayments.provider_order.reconcile` | worker | storepayments | payment attempt ID |
| `storepayments.fact.dispatch` | outbox worker | V2-068 orderroot | fact ID |
| `storepayments.refund.execute` | private worker | storepayments | obligation ID + attempt number |
| `storepayments.refund.reconcile` | worker/webhook | storepayments | refund attempt ID |
| `capture_verified` | storepayments | V2-068 orderroot | account + payment ID + captured amount; orderroot decides fulfil vs late capture under lock |
| `capture_failed` | storepayments | V2-068 orderroot | account + payment/order ID + terminal failure |
| `refund_pending` | storepayments | V2-068 orderroot | obligation + account + provider refund pending proof |
| `refund_succeeded` | storepayments | V2-068 orderroot | account + refund ID + amount |
| `refund_failed` | storepayments | V2-068 orderroot | obligation + definitive failed attempt |

Every fact contains tenant, store, order, provider-account scope, provider object references, integer paise, currency `INR`, occurrence time, source receipt/attempt, and a stable fact ID. It contains no raw payload, secret, customer PII, or free-form provider notes. The identifiers above match the pending V2-003 handoff but remain forbidden to compile against until the V2-003/V2-068 contract and fixtures merge and pass independent review.

V2-026 must publish `payments.razorpay.credentials.manage` for the private, step-up, audited activation of already-created secret-manager references and `payments.razorpay.diagnostics.read` for the outlet-scoped safe operator view. No credential-management HTTP route is added. Customer create/callback uses `order.payment.create`; customer read uses `order.read`.

V2-068 owns `payment_refundable_balance`, its migration, capture/allocation/reservation fields, and every mutation. It must publish read-only `orderroot.payment.describe` plus idempotent `orderroot.payment_initiation.authorize`, `orderroot.refund_execution.claim_due`, `orderroot.refund_execution.describe`, `orderroot.refund_execution.reserve`, and `orderroot.refund_execution.apply_outcome` commands before Plans 03 and 05 start. `payment.describe` returns only the safe order/payment/refund projection; `claim_due` leases outstanding obligations in bounded batches without reserving money and returns a stable execution identity whose expired lease is safely reclaimable. V2-012 never joins an orderroot transaction or writes that balance directly; it stores provider attempts and delivers verified facts/commands across the committed boundary.

### Public Problem Codes

Reuse existing `tenant.*`, `idempotency.*`, `webhook.signature_invalid`, `webhook.tenant_unresolved`, `provider.unavailable`, and `system.dependency_unready`. Publish:

- `payment_not_required`
- `payment.razorpay_disabled`
- `payment.order_ineligible`
- `payment.signature_invalid`
- `payment.provider_outcome_unknown`
- `payment.provider_fact_mismatch`
- `payment.manual_review`
- `refund.obligation_not_outstanding`
- `refund.attempt_blocked`
- `refund.provider_outcome_unknown`
- `refund.amount_exceeds_captured`

HTTP handlers must not expose provider bodies, secret references, internal attempt numbers, or raw identifiers beyond the safe view.

### Guards

All default to `false` and are local typed runtime configuration, not V2-048:

- `payments.razorpay.phase1.enabled`
- `payments.razorpay.order_create.enabled`
- `payments.razorpay.callback_verify.enabled`
- `payments.razorpay.webhook_ingest.enabled`
- `payments.razorpay.webhook_apply.enabled`
- `payments.razorpay.narrow_refunds.enabled`
- `payments.razorpay.live_mode.enabled`

Rollback disables new provider-order creation and new refund starts while preserving webhook ingestion, reads, reconciliation, existing reservations, fact dispatch, and recovery.

### Migration Reservations

- `202607200012_v2_012_store_payments.sql` — provider configuration, payment attempts, and fact outbox.
- `202607210012_v2_012_route_registry_seed.sql` — V2-050 route registry integration.
- `202607210069_v2_012_refund_execution.sql` — refund attempts after the merged V2-068 obligation/balance migration.
- `202607210014_v2_012_webhook_receipt_account_scope.sql` — Plan 07 atomic V2-004 receipt schema/code repair.

Execution must re-run the collision check immediately before creating each migration. Planning found conflicting unmerged V2-068 reservations (`202607200068_v2_068_order_root.sql` and `202607210068_v2_068_refund_obligations.sql`); the V2-068 owner must publish one canonical merged migration path before Plan 05 starts. V2-012 reserves neither identifier.

## Plans And Worktrees

| Plan | Worktree/branch | Scope | Starts after |
|---|---|---|---|
| 01 | `codex/v2-012-storepayments-schema` | Schema, models, RLS, guards | immediately |
| 02 | `codex/v2-012-razorpay-adapter` | Provider HTTP/crypto/fixtures | immediately; parallel with 01 |
| 03 | `codex/v2-012-payment-flow` | provider order, callback, state convergence | 01 + 02 + merged V2-003 facts + V2-068 authorization/fact contract |
| 04 | `codex/v2-012-webhook-facts` | verified webhook decisions, payment reconciliation, fact outbox | 01 + 02 + merged V2-003/V2-068 fact contract |
| 05 | `codex/v2-012-refunds` | immutable-obligation provider execution | 01 + 02 + merged V2-003/V2-038/V2-068; after Plan 04 shared fact store |
| 06 | `codex/v2-012-contract-integration` | five routes, OpenAPI, capability, generated client | 03–05 + V2-033 shared-file work merged |
| 07 | `codex/v2-012-runtime-integration` | V2-004 receipt seam, handlers, jobs, orderroot adapter | 06 + merged V2-003/V2-038/V2-068 |
| 08 | `codex/v2-012-operations` | telemetry, privacy, gates, smoke, rollback evidence | 07 |
| 09 | `codex/v2-012-production-review` | independent readiness verdict only | 08 and all required evidence |

Plans 01 and 02 are intentionally disjoint and concurrently mergeable. Plan 05 starts after Plan 04's shared fact/outbox store because refund reconciliation consumes it; it may use a fresh worktree but is not an independent parallel merge. Plans 06–08 must be rebased from current main after `codex/v2-033-parser-staging` or its replacement merges because those plans own shared V2-050/runtime/gate files.

The untracked V2-038 draft currently claims `refund_obligation_worker`, duplicate observability, and `cmd/core/main.go` registration that belong to V2-012 provider execution. This is a genuine cross-plan blocker: Plan 05/07 execution must not start until the V2-038 owner revises that draft to pure policy plus E2E/evidence consumption and the corrected contract merges. V2-012 must not edit or overwrite the other worktree's untracked plan files.

## Shared Files Reserved For Later Integration

Plans 01–05 must not edit:

- `services/core/internal/api/**`
- `services/core/internal/apiversioning/**`
- `services/core/internal/httpserver/**`
- `services/core/cmd/core/**`
- `services/core/internal/authz/**`
- `services/core/internal/jobs/**`
- `services/core/internal/observability/**`
- `services/core/internal/webhooks/**`
- `services/core/internal/db/*sql.go`, `services/core/internal/db/queries/**`, `services/core/sqlc.yaml`
- `packages/api-contracts/openapi/**`, `packages/api-contracts/fixtures/**`
- `packages/api-client-ts/src/generated/core.ts`
- repository gates, smoke scripts, `package.json`, and `pnpm-lock.yaml`

Plans 01–05 use handwritten, package-local pgx queries and test adapters. They do not edit central SQLC output. Plan 06 alone owns shared contract/generated files; Plan 07 alone owns shared runtime wiring; Plan 08 alone owns shared operations/gates.

## Review Continuity

Every implementation plan ends with an independent `gpt-5.6 Luna` review task. Use reasoning effort `xhigh` for schema/RLS, secrets/crypto, webhook/idempotency, money, refund, and production-readiness surfaces; use at least `high` elsewhere. Review against the active spec, this index, current main, and the exact diff. Fix all valid P0–P2 findings, rerun verification, and repeat review until no material finding remains. Reviewers may emit `REVIEW_CLEAN` for an intermediate slice; only Plan 09 may emit `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

## Planning-Document Verification

Run from the planning worktree:

```powershell
function Invoke-Checked([scriptblock]$Command) {
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "native command failed with exit $LASTEXITCODE" }
}
Invoke-Checked { corepack pnpm repo:spec --report json }
Invoke-Checked { corepack pnpm repo:docs --report json }
Invoke-Checked { git diff --check }
Invoke-Checked { git status --short }
```

Expected: spec and docs gates exit `0`; `git diff --check` reports no whitespace errors; status contains only `docs/plans/V2-012/**`. A missing or failing required command is a blocker, not success.
