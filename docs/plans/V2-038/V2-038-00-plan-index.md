# V2-038 Narrow Refund Intents Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the four Phase 1 refund-intent rules, then integrate them through the existing V2-068 order-root and V2-012 Razorpay authorities without creating a second transaction, balance, webhook, outbox, or provider authority.

**Architecture:** V2-038 is one deep, pure Go module: one trusted owning fact enters `refundintents.Decide`, and one data-only obligation decision leaves. V2-068 later persists that decision and owns the single refundable-balance row in the order-root transaction; V2-012 later creates provider attempts and changes execution reservations only through idempotent `orderroot` commands. Shared runtime wiring waits until all three contracts merge.

**Tech Stack:** Go 1.26.4, standard-library `testing`, JSON contract fixtures, pgx v5, PostgreSQL 16.8 forced RLS, V2-004 idempotency and webhook/outbox runtime, Razorpay original-payment refunds, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Authority And Current Evidence

Source precedence:

1. `docs/specs/V2-038-post-delivery-returns-and-refunds.md`
2. `docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md`
3. `docs/specs/V2-012-razorpay-full-integration.md`
4. `docs/specs/V2-003-reservation-saga.md`
5. `docs/specs/V2-016-picker-expo-app-device-pairing-picking-substitution-and-handoff.md`
6. `docs/specs/00-phase1-workflow-map.md`
7. `docs/agent-guides/v2-foundation-spec-usage.md`
8. `docs/plans/phase1-architecture-hardening/00-plan-index.md`

Fresh planning evidence captured on 2026-07-19:

- Planning base: `dacea919fb5545923ec303a31225bc8074c8ad6c`.
- The codebase graph is indexed and contains no `refundintents`, `orderroot`, `storepayments`, `refund_obligation`, or `payment_refundable_balance` implementation.
- `docs/plans/phase1-architecture-hardening/00-plan-index.md` exclusively reserves `services/core/internal/refundintents/**` and module-local testdata to V2-038 and reserves no V2-038 migration.
- `codex/v2-003-plans` contains an unmerged plan commit only. Its planned `orderlifecycle` types, source, and fixtures are forbidden until that published contract merges.
- The V2-012 planning worktree now contains an untracked
  `V2-012-05-narrow-refund-execution.md`. Its latest draft correctly leaves the
  refundable balance/reservation in V2-068 and claims sole ownership of provider
  execution/reconciliation worker behavior. It is still unaccepted; its
  migration and types remain forbidden until its provider/outcome requirements
  are reconciled and reviewed. V2-016 has no accepted implementation commit,
  and no V2-068 implementation worktree exists.
- The exact V2-038 spec SHA-256 at planning time is `0C076C737AF6A7417C04B1882203B0307782E8EE8BADE3406792DAA035FD7286`.
- The workflow map's phrase “three narrow refund reasons” is stale. The detailed V2-038 and V2-012 contracts both define the four reasons below and control.

## Foundation Usage Evidence

- Owning product/spec slice: V2-038 narrow refund eligibility and amount policy.
- API/runtime/RLS/idempotency/webhook/worker foundation: V2-004.
- Auth/capability/audit foundation: V2-026.
- `/v1`, route lifecycle, OpenAPI, and generated-client foundation: V2-050.
- Release evidence and repository gates: V2-001.
- Lifecycle facts: V2-003.
- Picker unavailable facts: V2-016.
- Order-root transaction and obligation persistence: V2-068.
- Razorpay execution and verified provider facts: V2-012.
- Forbidden/deferred dependencies: V2-048, PhonePe, broad returns, exchanges, pickup/dropoff returns, credit-note platform, 3PL returns, wallet/store credit, substitutions, automatic failed-delivery refunds, POS/ERP authority, a second webhook ledger, and a second outbox.
- New foundation introduced: No.

## Canonical Published Contract

### Owning facts and reasons

| Owning fact kind | Published reason | Source owner | Line identity |
| --- | --- | --- | --- |
| `accepted_customer_cancellation` | `customer_cancel_before_first_picked` | V2-003 | absent |
| `accepted_picker_line_unavailable` | `picker_line_unavailable` | V2-016/V2-003 | non-empty `line_id` plus positive `line_revision` |
| `accepted_all_lines_unavailable` | `all_lines_unavailable` | V2-003 | absent |
| `verified_late_capture_after_closed_order` | `late_capture_after_closed_order` | V2-012/V2-003 | absent |

The line reason includes both `line_id` and `line_revision`. Order-scoped reasons require `line_id == ""` and `line_revision == 0`. This removes the unsafe ambiguity in “order/reason/line revision”: revisions can repeat across different lines.

### Amount and no-obligation rules

| Case | Result |
| --- | --- |
| Captured Razorpay customer cancellation | `captured_paise - allocated_obligation_paise` |
| Captured Razorpay unavailable line | exact frozen unavailable-line total |
| Captured Razorpay all-lines unavailable | remaining unallocated captured liability, including the frozen delivery fee |
| Verified capture after closed/released order | remaining unallocated captured liability; fulfilment stays closed |
| Razorpay with zero captured or zero remaining | valid no-obligation decision |
| COD or pay-at-pickup | valid no-provider-obligation decision |
| Prepaid failed delivery | not allowlisted; operator-assisted only |

`allocated_obligation_paise` is the sum of all immutable obligations for the payment regardless of attempt state. `refundintents` has no provider-attempt input, so a pending, unknown, succeeded, or verified-failed attempt cannot change business liability.

The final unavailable line emits only `all_lines_unavailable`; it does not also emit `picker_line_unavailable`. Earlier line obligations remain allocated, and the terminal rule returns only the remaining balance.

### Problems, commands, interfaces, and fixtures

- V2-038 publishes no HTTP route and no public HTTP problem code.
- Malformed internal facts return the bounded private module issue `refund_intent.invalid_fact`; later adapters map internal failures through existing V2-004 problems rather than registering a V2-038 API taxonomy.
- V2-038 publishes no command, job, provider payload, database record, event, outbox row, or generated client.
- The only product interface is:

```go
func Decide(fact OwningFact, liability CapturedLiability) (ObligationDecision, ValidationResult)
```

- The stable fixture is `services/core/internal/refundintents/testdata/contract.json`.
- Downstream consumers import the merged Go package and use the merged fixture only after the V2-038 contract commit lands. They never copy source or fixtures from an unmerged worktree.

## Module Boundary Validation

The deletion test confirms the split:

- Deleting `refundintents` would duplicate four eligibility/amount rules across cancellation, picking, payment-fact, and provider paths; the module earns locality.
- Persistence, locks, idempotency, RLS, and execution remain hidden behind the deeper `orderroot` and `storepayments` interfaces.
- No repository interface is added to V2-038 because it has no I/O.
- No generic money package is added. V2-038 uses bounded `int64` fields named `*_paise` and does not import `catalog`.
- No saga context is added. V2-003 is explicitly not a reservation saga, and V2-038 has no long-running state.

## Exclusive File And Migration Ownership

| Slice | Exact owned paths | Reserved migration |
| --- | --- | --- |
| Plan 01: V2-038 policy | `services/core/internal/refundintents/policy.go`, `policy_test.go`, `architecture_test.go`, `testdata/contract.json` | None; do not create `202607200038` |
| Plan 02: V2-068 obligation integration | `services/core/internal/orderroot/refunds.go`, `refunds_postgres.go`, `refunds_test.go`, `refunds_postgres_integration_test.go`, `testdata/refunds.json`, and one additive V2-068 migration | `202607210068_v2_068_refund_obligations.sql` |
| Plan 03: V2-012 execution dependency | Canonical implementation ownership remains in the V2-012 plan set. Plan 03 is a reconciliation/acceptance gate and must not create competing `storepayments` files or schema. | The unmerged V2-012 claim `202607210013` is forbidden until reconciled and centrally reserved |
| Plan 04: cross-owner runtime evidence | `docs/release/production-readiness/v2-038/runtime/commands.json`, `e2e-results.md`, `rollback-drill.md`, and `review-verdict.md` only | None |
| Plan 05: independent review | `docs/release/production-readiness/v2-038/**` except the Plan 04-owned `runtime/**` subtree | None |

Plan 02 uses only its additive V2-068 migration and never edits an applied base
migration. Plan 03 does not reserve a migration; the accepted V2-012 owner must
resolve its current conflicting reservation before implementation.

## Shared And Generated Files Reserved For Later Owners

Plans 01 through 03 must not edit:

- `services/core/cmd/core/**`
- `services/core/internal/httpserver/**`
- `services/core/internal/jobs/**`
- `services/core/internal/observability/**`
- `services/core/internal/api/problem.go`
- `services/core/internal/authz/capability.go`
- `services/core/internal/db/queries.go`
- `services/core/internal/db/queries/**`
- `services/core/internal/db/*sql.go`
- `services/core/sqlc.yaml`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/openapi_test.go`
- `services/core/internal/api/route_record.go`
- `services/core/internal/api/route_record_test.go`
- `services/core/internal/apiversioning/**`
- `packages/api-contracts/openapi/**`
- `packages/api-contracts/fixtures/**`
- `packages/api-client-ts/src/generated/core.ts`
- `packages/api-client-ts/openapi-client-manifest.json`

V2-038 has no public route, so Plan 04 must prove these OpenAPI/generated files remain unchanged. If a later accepted spec adds a route, a separate V2-050 contract plan must own it.

## Ordered Plans

| Order | Plan | Can start when | Independently mergeable result |
| --- | --- | --- | --- |
| 01 | `V2-038-01-refund-policy-rules.md` | Now, from the reconciled accepted Phase 1 base | Pure four-reason policy and fixture contract |
| 02 | `V2-038-02-orderroot-obligation-integration.md` | Plan 01, V2-003/V2-016/V2-068, and V2-012 base-payment schema/fact contracts merged | Atomic obligation/allocation persistence behind `orderroot` |
| 03 | `V2-038-03-storepayments-execution-integration.md` | Plans 01–02 merged; reconcile the unaccepted V2-012 draft before code | Accepted V2-012 provider-attempt/reconciliation plan using V2-068 reservation commands |
| 04 | `V2-038-04-runtime-and-e2e-integration.md` | Corrected V2-012 plan implemented, merged, and reviewed plus lifecycle/picking/failed-delivery contracts | Evidence-only cross-owner proof; no second worker |
| 05 | `V2-038-05-independent-production-readiness-review.md` | All prior slice reviews and fresh evidence available | Independent verdict only |

## Parallel Execution

- Plan 01 can run immediately in `codex/v2-038-policy`.
- V2-003 and V2-016 data-only contract work may proceed in parallel in their disjoint paths. Their source and fixtures remain forbidden to Plan 01 until merged.
- V2-068 and V2-012 planning/contract work may proceed in parallel. Plan 03 is
  an acceptance gate; only the later accepted V2-012 implementation submits
  provider refunds after Plan 02 merges.
- Plan 04 is deliberately later and evidence-only; V2-012 alone owns provider
  worker/reconciliation registration and runtime wiring.
- Generated/OpenAPI work does not run for V2-038 because there is no route.
- Every implementation worktree must start from an explicitly reconciled accepted base. At planning time local `main` is 2 commits ahead and 105 commits behind `origin/main`; implementers must not guess which side controls.

## Required Skills By Plan

| Plan | Required skills |
| --- | --- |
| 01 | `using-git-worktrees`, `ponytail:ponytail` (`full`), `codebase-design`, `test-driven-development`, `golang-testing`, `zapna-paise-discipline`, `systematic-debugging` on failures, `verification-before-completion`, `requesting-code-review`, `zapna-slice-review-verdict` |
| 02 | All Plan 01 skills plus `golang-database`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india` |
| 03 | `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, `requesting-code-review`, `zapna-slice-review-verdict` |
| 04 | `executing-plans`, `dispatching-parallel-agents`, `ponytail:ponytail`, `codebase-design`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, `zapna-slice-review-verdict` |
| 05 | `dispatching-parallel-agents`, `zapna-slice-review-verdict`, `code-review`, `codebase-design`, `verification-before-completion`; use `review-failure-invariants` only if the same material failure class recurs |

Every plan must tell Ponytail to reuse merged foundations, avoid speculative seams, add no dependency, and stop at the smallest implementation that satisfies the published interface.

## Transaction, Idempotency, RLS, Failure, Retry, And Rollback Contract

- V2-038 Plan 01 has no transaction, persistence, RLS, retry, or side effect.
- V2-068 starts the tenant-scoped transaction and preserves the global lock order: V2-004 idempotency record, order root, refundable balance, window, ascending stock accounts, then child rows.
- The lifecycle/order-line transition, immutable obligation, allocated total, successful idempotency result, audit, and any durable order-root facts commit together or all roll back.
- Unique obligation identity is tenant/order/reason plus `(line_id, line_revision)` for line reasons and explicit absent-line sentinel values for order reasons.
- Database constraints and locked application checks both enforce `0 <= allocated_obligation_paise <= captured_paise`.
- V2-012 creates a prepared attempt before any provider call, then requests an idempotent execution reservation through `orderroot`. Provider submission begins only after that reservation commits.
- Unknown provider attempts keep their reservation and block a new attempt. Verified failure releases only the execution reservation through an order-root fact; the immutable obligation remains outstanding. A new numbered attempt reuses the same obligation amount.
- Succeeded outcomes move the reservation to completed through the existing `store_payment_fact_outbox`. That outbox is provider-outcome delivery to `orderroot`, not a refund-request outbox.
- A crash before provider submission replays the prepared attempt and reservation. A crash after submission but before recording the response marks/reconciles the same attempt as unknown; it never creates a second live attempt.
- Rollback may stop new provider attempts, but it must preserve signed webhook ingest, unknown reconciliation, outstanding obligations, reservations, provider facts, reads, audit, and operator recovery.

## Security, Privacy, And Observability

- Tenant/store/order/provider scope is derived from persisted facts, never request or provider-body tenant fields.
- Provider credentials, raw provider payloads, customer identifiers, phone, address, and payment identifiers are absent from V2-038 facts and fixtures.
- Logs/traces may carry tenant and request correlation. Metric labels use
  bounded enums only and never contain tenant ID, request ID, `line_id`,
  provider reference, raw error, or amount.
- Plan 01 emits no telemetry. The accepted V2-012 plan alone owns refund
  runtime telemetry. Plan 04 reads scrubbed evidence only.
- No customer or operator route is added by this spec.

## Mandatory Implementation And Review Protocol

- [ ] Every PowerShell verification block begins with
  `$ErrorActionPreference = 'Stop'` and
  `$PSNativeCommandUseErrorActionPreference = $true`. Check `$LASTEXITCODE`
  immediately on hosts that do not support the latter. Never allow a later
  successful command to mask an earlier native failure.
- [ ] Use TDD: write one failing test, run it and record the expected failure, implement the minimum code, and rerun it green.
- [ ] Use Ponytail full in every plan. No interface with one implementation, repository, factory, configuration, generic payment abstraction, or new dependency may be added without an existing second implementation or accepted requirement.
- [ ] Record exact commands, exit codes, pass/fail summaries, and artifact paths.
- [ ] Missing Postgres, Docker, provider credentials, staging evidence, upstream contract, or reviewer verdict is a blocker, not a pass.
- [ ] After every implementation plan, independent GPT-5.6 Luna reviewer(s) review the bounded diff against the plan and specs. Use `high` by default and `xhigh` for money, RLS, idempotency, migrations, provider execution, privacy, and transaction seams.
- [ ] Fix every valid P0–P2 finding with TDD, rerun verification, and request a fresh review until no material finding remains.
- [ ] Reviewers are read-only and emit both `slice_scope_verdict` and `production_readiness_verdict`.
- [ ] Only Plan 05 may emit `APPROVE_PRODUCTION_READY`. Conditional approval is `BLOCK_NOT_PRODUCTION_READY`.

## Final Verification For The Plan Set

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core
go test ./internal/refundintents -count=1
go test ./internal/orderroot ./internal/storepayments -count=1
go test ./... -count=1
Pop-Location
corepack pnpm db:migration:check --report json
corepack pnpm api:check-drift --report json --spec V2-038
corepack pnpm repo:spec
corepack pnpm repo:docs
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
git diff --check
```

Expected:

- Every command exits `0` in a provisioned implementation environment.
- `api:check-drift` reports no change because V2-038 has no route or generated client.
- The repo-wide migration gate exits zero; focused owner tests prove the exact
  canonical V2-068 and accepted V2-012 additive migrations. No V2-038 migration
  exists.
- Postgres integration tests use a non-superuser, non-`BYPASSRLS` role. If `ZAPNA_TEST_DATABASE_URL` is absent, that evidence is `BLOCKED`.
- Windows with `CGO_ENABLED=0` cannot supply `go test -race`; require fresh Linux/CGO race evidence for concurrent money paths before production review.

## Acceptance Criteria

- [ ] The exact four reasons and exact paise rules are implemented once in `refundintents`.
- [ ] COD/pay-at-pickup and pre-capture cancellation never create provider obligations.
- [ ] Existing obligation allocation is independent of provider-attempt state.
- [ ] V2-068 is the sole obligation/balance transaction authority.
- [ ] V2-012 is the sole Razorpay attempt/execution authority.
- [ ] No broad returns platform, automatic failed-delivery refund, automatic stock restoration, second outbox, second webhook ledger, or public refund endpoint exists.
- [ ] Full production readiness stays blocked until Plan 05 independently approves the declared scope.
