# V2-038 / V2-012 Refund Execution Contract Reconciliation Plan

> **For agentic workers:** Use `executing-plans`, `test-driven-development`,
> `ponytail:ponytail`, `codebase-design`, `golang-database`,
> `golang-testing`, `golang-security`, `zapna-with-tenant`,
> `zapna-idempotency-pattern`, `zapna-paise-discipline`,
> `zapna-pii-scrubber-india`, `systematic-debugging`,
> `verification-before-completion`, `requesting-code-review`, and
> `zapna-slice-review-verdict`.

**Goal:** Reconcile the unmerged V2-012 refund-execution draft with V2-038 and
V2-068, then make the accepted V2-012 plan the sole executable owner of
Razorpay refund attempts, terminal facts, and reconciliation.

**Bounded scope:** This V2-038 worktree changes planning documents only. It
does not create `storepayments` code, schema, webhook mappings, provider
payloads, or a competing migration.

The reconciliation executes in the V2-012 planning worktree and owns only:

- `docs/plans/V2-012/V2-012-00-plan-index.md`
- `docs/plans/V2-012/V2-012-05-narrow-refund-execution.md`
- `docs/plans/V2-012/V2-012-07-runtime-and-foundation-integration.md`
- `docs/plans/V2-012/V2-012-08-observability-security-and-rollout.md`
- `docs/release/production-readiness/v2-012/evidence/05-refunds/**`

Commit boundary: those plan/evidence files only; production code is committed
later by the accepted V2-012 execution plan.

**Architecture:** V2-068 owns immutable obligations, captured liability, and
per-obligation execution reservations. V2-012 owns immutable provider-attempt
request identity, Razorpay I/O, signed provider evidence, and one monotonic
outcome fact. It consumes only the merged `orderroot.RefundWorkSource`,
`ReserveRefundExecution`, and `ApplyRefundOutcome` contracts.

## Current Evidence And Blocking Conflict

The latest untracked V2-012 plan
`docs/plans/V2-012/V2-012-05-narrow-refund-execution.md` correctly leaves
balance/reservation writes in V2-068 and claims sole provider worker ownership,
but it remains unaccepted and its migration identifier is not centrally
reserved. Until the V2-012 owner accepts the complete provider/outcome/runtime
requirements below, all V2-012 refund types, schema, and migration remain
forbidden dependencies. Plan 03 itself may execute after Plan 02 publishes the
stable orderroot contract; V2-012 production code and Plans 04–05 remain
blocked until Plan 03 obtains acceptance.

## Exact Contract The Accepted V2-012 Plan Must Publish

```go
type ExecuteRefundResult string

const (
	RefundNoWork       ExecuteRefundResult = "no_work"
	RefundSubmitted    ExecuteRefundResult = "submitted"
	RefundUnknown      ExecuteRefundResult = "unknown"
	RefundSatisfied    ExecuteRefundResult = "satisfied"
	RefundRetryReady   ExecuteRefundResult = "verified_failed_retry_ready"
	RefundManualReview ExecuteRefundResult = "manual_review"
)

type RefundExecutor interface {
	ExecuteOutstandingRefund(context.Context, orderroot.RefundWorkScope) (ExecuteRefundResult, error)
	ReconcileUnknownRefund(context.Context, orderroot.RefundWorkScope, uint32) (ExecuteRefundResult, error)
}
```

The accepted attempt record has immutable composite
tenant/store/order/payment/provider-account/obligation identity,
`attempt_number`, `amount_paise`, `receipt`, provider idempotency key, and
canonical request-body hash. Composite foreign keys bind it to the original
V2-068 obligation identity, captured payment, and immutable provider
account/config lineage. Provider-ref
uniqueness is tenant-plus-account scoped. A database test rejects any update
to request identity and any wrong obligation/order/payment/store/account
association.

One unique terminal-fact identity exists per
`(tenant_id, obligation_id, attempt_number)`, independent of outcome or
delivery source. HTTP response, signed webhook, and reconciliation all
compare-and-set the same attempt terminal state and upsert that same fact.
Identical evidence converges; contradictory terminal evidence changes the
attempt to manual review, retains the reservation, and emits no second fact.

## Provider Classification Frozen For V2-012

| Evidence | Attempt/result | Reservation |
| --- | --- | --- |
| Validated `processed` terminal proof | `succeeded` / `RefundSatisfied` via one outcome fact | move exact active reservation to completed |
| Allowlisted validated `failed` terminal proof | `verified_failed` / `RefundRetryReady` via one outcome fact | release exact active reservation |
| `pending`, transport timeout/reset, 5xx, 409/in-progress, malformed 2xx, duplicate-idempotency ambiguity | `unknown` | retain |
| Auth/config error, payment/account/amount/reference mismatch, contradictory terminal proof | `manual_review` | retain |
| Generic 4xx without allowlisted non-acceptance proof | `manual_review` | retain |

No generic status class may release money. A synchronous terminal response
must durably write the same unique safe outcome fact before returning a
terminal result; a webhook is not required for correctness.

Unknown reconciliation replays the byte-identical POST using the stored
idempotency key and body, or fetches the stored provider refund ID when one is
known. It never creates attempt N+1. Only an applied verified-failure fact makes
the next numbered attempt eligible.

## Ordered Reconciliation Tasks

### Task 1: Reconcile ownership before code

- [ ] In the V2-012 worktree, revise its plan index and narrow-refund plan so
  V2-068 alone owns balance/allocation/reservation and the accepted V2-012 plan
  uses the merged orderroot contracts.
- [ ] Resolve and centrally record the V2-012 additive migration identifier.
  Do not implement or merge `202607210013` while it is only an untracked,
  conflicting claim.
- [ ] Require the merged V2-004 transaction-aware signed-webhook receipt port.
  Current receipt APIs are not a license for direct SQL or a two-transaction
  receipt/fact seam.
- [ ] Obtain independent V2-012/V2-068 architecture review. Required verdict:
  `APPROVE_SLICE_SCOPE`.

### Task 2: Make the canonical V2-012 plan executable

The V2-012 owner must reserve exact storepayments files, the additive
migration, and the exact existing webhook mapper/allowlist path after its base
contract merges. Its TDD tasks must include complete Go/SQL/JSON for:

- immutable request identity and composite merchant/payment FKs;
- prepared → submitted → unknown/terminal monotonic transitions;
- persist-before-submit and provider I/O outside every transaction;
- response/webhook/reconciliation convergence on one fact;
- missing/forged signature rejection before mutation;
- timeout with no webhook, same-attempt reconciliation, 409, pending,
  processed, allowlisted failed, generic 4xx, 5xx, mismatch, credential
  rotation, contradictory evidence, crash-before-fact-ack, duplicate delivery,
  and replay after V2-004 idempotency expiry;
- crash after `prepared` before reserve reuses the same attempt and reserve
  command; reserve rejection performs zero provider I/O; crash after reserve
  before provider I/O makes that prepared/submitted attempt worker-eligible and
  reuses its stored body/key; neither seam creates attempt N+1;
- bounded, scrubbed problem codes and no raw body/credential/customer data.
- bounded audit actions `refund.prepare`, `refund.reserve`,
  `refund.submit`, `refund.terminal`, and `refund.manual_review`; a pre-submit
  audit failure prevents provider I/O, while a post-provider audit failure
  leaves the same attempt safely reconcilable with its stored idempotent body.
  Tests prove audit fields contain no credentials, raw provider body, customer
  identifiers, or unsafe provider/payment identifiers.
- `services/core/internal/storepayments/refund_e2e_integration_test.go` with
  exact selectors `TestRefundE2E_TimeoutWithoutWebhook`,
  `TestRefundE2E_VerifiedFailureRetry`,
  `TestRefundE2E_DuplicateOutcomeAndCrash`, and
  `TestRefundE2E_RollbackGuard`.
- the sole V2-012 production poller/reconciler registration, telemetry, guard,
  and shared wiring paths. New submissions may be disabled, but signed webhook
  ingest, outcome-fact dispatch, and same-attempt reconciliation remain
  registered. V2-038 owns no second worker or telemetry.

Receipt and idempotency tests are relational: same persisted attempt means the
same allowed-character key and byte-identical body; different attempt identity
means a different key. Do not publish an unverifiable example hash.

### Task 3: Verify the accepted V2-012 implementation

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (-not $env:ZAPNA_TEST_DATABASE_URL) {
  throw 'BLOCKED: ZAPNA_TEST_DATABASE_URL is required'
}
corepack pnpm db:migration:check --report json
Push-Location services/core
go test ./internal/storepayments -run 'Test.*Refund' -count=1
go test ./internal/storepayments -count=1
go vet ./internal/storepayments
Pop-Location
git diff --check
```

`db:migration:check` is only the repo-wide migration gate. Focused Postgres
tests must assert the accepted identifier, schema, RLS, composite FKs,
immutability, and concurrency. Fresh Linux/CGO race evidence is also required.

### Task 4: Independent review

Dispatch GPT-5.6 Luna at `xhigh` across provider security/idempotency and
money/transaction/RLS surfaces. Fix every valid P0–P2 finding and repeat until
`APPROVE_SLICE_SCOPE`. Conditional approval is a block.

## Acceptance Criteria

- [ ] One accepted V2-012 plan and migration owner exists; this V2-038 plan
  creates no parallel provider authority.
- [ ] V2-068 alone owns liability and exact per-obligation reservation state.
- [ ] Every terminal evidence source converges on one monotonic outcome fact.
- [ ] Unknown attempts reconcile on the same attempt; ambiguity never releases
  money.
- [ ] Tenant/store/payment/provider-account isolation and signed webhook
  verification are executable tests.
- [ ] No public refund route, refund-request outbox, second receipt ledger,
  broad return, or V2-048 dependency appears.
