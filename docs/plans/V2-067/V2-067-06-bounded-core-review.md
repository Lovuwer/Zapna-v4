# V2-067 Bounded Core Independent Review Plan

> **Reviewer mode:** Read-only. Use GPT-5.6 Terra at `xhigh` for source
> authority and module/dependency adjudication. In parallel, use three
> independent GPT-5.6 Luna reviewers at `xhigh` with the distinct scopes below.
> Use Ponytail full and the security/privacy/database/testing skills applicable
> to each lane. No reviewer edits files or approves their own work.

**Goal:** Decide whether the bounded V2-067 core is review-clean for merge into
its declared tranche. This is not implementation completion for V2-067 and is
never a production-readiness approval.

## Entry Packet

The planning/implementation owner provides:

- pinned source SHA, Plan 01/03/05 commit SHAs, exact cumulative diff, and
  collision scan;
- Plan 02 and Plan 04 verdicts;
- V2-004 migration-authority merged/verified evidence;
- every Plan 01/03/05 command, exit code, pass/fail/skip summary, artifact path,
  and final worker `TERMINATED` status;
- applicable AGENTS, V2 foundation guide, V2-026/V2-004 Plan 00, V2-067 spec,
  and Plans 00-07.

Reject a moving working tree or incomplete evidence packet. Verify the
cumulative diff contains only:

```text
services/core/migrations/202607230067_v2_067_customer_context.sql
services/core/migrations/202607230167_v2_067_receiver_snapshot.sql
services/core/internal/customercontext/facts.go
services/core/internal/customercontext/facts_test.go
services/core/internal/customercontext/testdata/v2_067_consumer_contract.json
services/core/internal/customercontext/store.go
services/core/internal/customercontext/store_test.go
services/core/internal/customercontext/store_integration_test.go
services/core/internal/customercontext/module.go
services/core/internal/customercontext/module_test.go
services/core/internal/customercontext/receiver_store.go
services/core/internal/customercontext/receiver_store_integration_test.go
```

## Parallel Independent Lanes

### Terra: ownership, source authority, and dependency graph

Required skills: `dispatching-parallel-agents`, Ponytail full,
`codebase-design`, and `domain-modeling`.

- Confirm V2-026 remains the only identity/session/OTP/phone-normalization
  authority, V2-004 remains tenant/audit/idempotency/migration authority,
  V2-014 remains serviceability/provider authority, V2-050 owns generated
  surfaces, and V2-068 remains cart/quote/order authority.
- Confirm the module is a deep stable fact seam, not table leakage or a second
  client/adapter/runtime.
- Confirm both migrations are unique, ordered, reversible for their stated
  empty-only contract, and based only on merged foundations.
- Confirm every out-of-tranche integration is isolated in Plan 07.

### Luna A: auth, RLS, and privacy

Required skills: `dispatching-parallel-agents`, Ponytail full,
`golang-security`, `golang-testing`, `zapna-with-tenant`,
`zapna-india-otp-dlt`, and `zapna-pii-scrubber-india`.

- Attack missing/malformed transaction settings, same-tenant cross-customer
  access, cross-tenant access, wrong actor types, inactive identity, forged
  request identity, owner-role leakage, and RLS bypass.
- Trace every raw profile/address/receiver value through errors, audit,
  idempotency, logs, metrics, traces, analytics, fixtures, and evidence.
- Confirm no receiver raw-read/reveal seam and no phone-based account/session
  authority exists.

### Luna B: deletion, minimization, and receiver disclosure

Required skills: `dispatching-parallel-agents`, Ponytail full,
`domain-modeling`, `golang-database`, `golang-security`,
`golang-testing`, `zapna-with-tenant`, and `zapna-pii-scrubber-india`.

- Prove insert-only receiver immutability and address-version snapshot
  consistency.
- Prove ordinary code cannot minimize/delete/reveal receiver or address data.
- Confirm the schema does not falsely complete account deletion and that
  retention-owned integration remains blocked on completed order/delivery
  policy.
- Confirm the future rider rule remains: assigned rider only, after pickup and
  before delivered/failed/cancelled, audited per reveal, terminal cache purge.

### Luna C: executability, failures, and evidence

Required skills: `dispatching-parallel-agents`, Ponytail full,
`golang-database`, `golang-security`, `golang-testing`,
`zapna-idempotency-pattern`, `zapna-cloud-worker`, and
`verification-before-completion`.

- Walk every RED/GREEN instruction from a clean prerequisite state; verify
  exact paths, symbols, selectors, expected failure, and merge order.
- Check transaction boundaries, locks, expected versions, idempotency replay,
  concurrent selection drift, audit failure, serialization retry, and rollback.
- Reconcile claimed command evidence with source SHAs and ensure worker
  termination and zero-skipped required integration tests.
- Confirm rollback never suggests destructive cleanup of live customer data.

## Reproduction Rules

Reviewers reuse recorded evidence. A reviewer may use `zapna-cloud-worker` for
one focused reproduction only after identifying a concrete material finding.
Never run repository-wide, Docker, app, OTP-provider, or generated-client
suites. Start the worker once for all reproductions, run commands only through
`scripts/worker.ps1`, stop it, and require `TERMINATED`.

## Finding And Repair Protocol

Each finding must include P0-P3 severity, exact file/line, evidence or focused
reproduction, violated invariant, and owning plan. Terra confirms source-owner
claims; the relevant Luna lane confirms behavioral/security claims. A claim is
material only after it is reproducible or directly proven from the diff.

For each valid P0-P2:

1. return it to Plan 01, 03, or 05;
2. add a focused failing regression where behavior is involved;
3. make the smallest owner-path repair;
4. rerun only the affected focused gate and the slice gate;
5. issue a new immutable SHA/evidence packet; and
6. repeat every materially affected independent lane.

Do not chase P3 style preferences unless they obscure an invariant. Repeat
until no valid P0-P2 remains or an external prerequisite blocks progress.

## Verdict

Each lane emits `PASS_NO_MATERIAL_FINDINGS` or
`BLOCK_MATERIAL_FINDINGS` with its finding ledger. The final bounded verdict
is:

```text
bounded_core_verdict: APPROVE_BOUNDED_CORE | BLOCK_BOUNDED_CORE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

`APPROVE_BOUNDED_CORE` requires all four lanes to have no valid P0-P2,
complete verification evidence, and cleared V2-004 migration authority.
Conditional approval counts as `BLOCK_BOUNDED_CORE`. Even approval means only
safe-to-merge bounded facts; Plan 07 integrations and the remainder of V2-067
stay incomplete.
