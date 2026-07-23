# V2-012 Payment Persistence And Guards Implementation Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`. Keep the persistence API narrow and package-local.

**Goal:** Add the durable V2-012 provider configuration, payment-attempt, and fact-outbox records, forced-RLS policies, state constraints, typed models, and fail-closed guards needed by later slices.

**Bounded scope:** This plan creates no handler, provider call, refund attempt, order mutation, generated contract, central SQLC output, or runtime job. It owns only the files listed below.

**Architecture:** A package-local Postgres store runs through `db.WithTenant`; rows are scoped by tenant, store, and the immutable provider account copied at first submission. Money uses signed 64-bit integer paise with positive/non-negative constraints and currency `INR`. Durable attempt transitions are conditional and monotonic. V2-068 owns `payment_refundable_balance`; this slice neither creates nor mutates it. Plan 07 atomically repairs V2-004 receipt schema and code.

**Foundation evidence:** V2-004 already owns tenant context, RLS, durable idempotency, and the receipt ledger. V2-024 owns `store`. V2-068 will own orders and refund obligations. V2-048 is forbidden.

**Owning files:**

- Create `services/core/migrations/202607200012_v2_012_store_payments.sql`
- Create `services/core/internal/storepayments/doc.go`
- Create `services/core/internal/storepayments/model.go`
- Create `services/core/internal/storepayments/guards.go`
- Create `services/core/internal/storepayments/problems.go`
- Create `services/core/internal/storepayments/store.go`
- Create `services/core/internal/storepayments/store_postgres.go`
- Create `services/core/internal/storepayments/model_test.go`
- Create `services/core/internal/storepayments/guards_test.go`
- Create `services/core/internal/storepayments/store_postgres_test.go`

Do not edit shared/generated files listed in Plan 00.

## Exact-Head PostgreSQL Fixture Ownership

`services/core/internal/storepayments/store_postgres_test.go` is V2-012-owned.
Its private fixture stages only the accepted baseline plus the exact V2-012
migration head. The fixture is test-only and confers no production migration
or ACL authority. V2-004 Plan 11 owns its exact AST admission. V2-068, V2-071,
and future migrations are forbidden dependencies.

The earlier blanket skip language is superseded by the V2-012 exact-head
fixture repair commit and must never be interpreted as approval.

## Task 1: Freeze States, Problems, And Guards

- [ ] Write failing table tests for the exact canonical payment states: `provider_order_submitted`, `provider_order_created`, `checkout_pending`, `provider_order_unknown`, `verified_paid`, `verified_failed`, `expired`, and `manual_review`.
- [ ] Write failing tests for allowed monotonic transitions, rejecting captured-amount/currency/account mismatches, and integer overflow/negative paise.
- [ ] Write failing guard tests proving every guard defaults off and rollback preserves ingest, apply, read, reconciliation, reservation recovery, and fact dispatch.
- [ ] Implement only the types, validation, transition table, public problem constants, and typed `GuardSet` needed to pass those tests.

Run:

```powershell
Push-Location services/core
go test ./internal/storepayments -run 'Test(Payment|Guard|Problem)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: targeted tests pass; no handler or provider client exists.

## Task 2: Create The Product Migration

- [ ] Re-run `rg -n "202607200012" services/core/migrations docs/plans` and stop on a conflicting owner.
- [ ] In the migration create `store_payment_provider_config`, `razorpay_payment_attempt`, and `store_payment_fact_outbox`.
- [ ] Store only secret-manager references and non-secret key IDs; prohibit secret material and raw payload columns.
- [ ] Enforce one logical payment attempt per `(tenant_id, order_id, provider)` regardless of later store-account/config rotation; persist the immutable provider-account ref selected at first submission, plus unique deterministic receipt per account, account-scoped provider-order/payment references, exact `INR`, and paise checks.
- [ ] Add payment-reconciliation fields: `reconcile_available_at`, bounded attempt count, lease owner, lease expiry, last safe error code, and reconciliation version; make checkout-payment ambiguity orthogonal to the canonical payment state.
- [ ] Give the outbox a stable `fact_id`, unique outcome identity, `available_at`, lease owner/expiry, attempts, last safe error code, delivered timestamp, and conditional claim/ack fields.
- [ ] Add `ENABLE ROW LEVEL SECURITY`, `FORCE ROW LEVEL SECURITY`, tenant/store policies using the existing setting helpers, and least-privilege grants for every V2-012 table.
- [ ] Use Goose `Up`/`Down`; make `Down` refuse destructive removal when durable payment rows exist.

Expected schema facts: no `refund_obligation`, no `razorpay_webhook_event`, no order table, no plaintext credential, no floating-point money.

## Task 3: Implement The Transactional Store

- [ ] Define a concrete `Store` whose methods accept `db.Tx`; do not let it begin hidden nested transactions.
- [ ] Implement submitted-attempt insert, conditional state update, fact insert, outbox claim, conditional ack/release, account/store configuration lookup, and conditional reconciliation claim/finalize/release with expired-lease recovery.
- [ ] Implement `CreateProviderConfigTx`, `ActivateProviderConfigTx`, and `RetireProviderConfigTx` with config-version compare-and-swap, one active config per store/environment, immutable historical versions, server-generated webhook binding, and no secret bytes.
- [ ] Add an architecture test/import rule proving `storepayments` contains no `payment_refundable_balance` SQL and does not import V2-068 persistence internals.
- [ ] Require the existing V2-004 `db.TenantContext`/`db.WithTenant` contract at every entry point; never accept tenant/store authority from a provider body.
- [ ] Return typed conflicts for duplicate receipt, mismatched replay, stale version, unknown provider outcome, and invariant violation.
- [ ] Add real-Postgres tests for cross-tenant denial, missing tenant context, owner-bypass prevention, concurrent one-attempt creation, config rotation during unknown/replay, wrong-store secret handles, and reconciliation lease recovery.

Run:

```powershell
corepack pnpm db:migration:check --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/storepayments -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

For required RLS/concurrency evidence:

```powershell
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-012 Postgres/RLS verification' }
Push-Location services/core
go test -tags=integration ./internal/storepayments -run 'Test.*(Postgres|RLS|Concurrent)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 4: Independent Review

- [ ] Ask an independent `gpt-5.6 Luna` reviewer with `xhigh` reasoning to inspect schema ownership, migration rollback, forced RLS, money constraints, logical-attempt uniqueness, reconciliation/config transaction seams, secret/PII fields, collision safety, and forbidden dependencies.
- [ ] Fix every valid P0–P2 finding and rerun all commands above.
- [ ] Record commands, exit codes, test summaries, DSN evidence, and the final `REVIEW_CLEAN` result under `docs/release/production-readiness/v2-012/evidence/01-payment-persistence/`.

**Acceptance criteria:** The migration and package tests pass against real PostgreSQL; cross-tenant access and owner bypass fail; config/account rotation cannot create a second logical provider order; no provider call can occur; every default guard is off; review has no material finding. Missing database evidence blocks the slice.

**Dependencies and concurrency:** No unmerged product dependency. May run concurrently with Plan 02 in a separate worktree. Plan 03 and Plan 04 depend on its merged models/migration.
