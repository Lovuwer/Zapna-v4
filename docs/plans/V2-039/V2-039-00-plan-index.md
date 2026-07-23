# V2-039 Phase 1 Commercial Configuration Plan Index

> **Planning status:** bounded implementation plan only. Nothing in this plan set
> is an implementation or production-readiness claim.

## 1. Owning specification and tranche

- **Owning spec:** `docs/specs/V2-039-store-promotions-and-coupons.md`.
- **Bounded tranche:** the outlet-scoped, immutable commercial facts required by
  V2-068:
  `minimum_order_subtotal_paise`, `delivery_fee_paise`, and
  `free_delivery_subtotal_threshold_paise`.
- **Owning foundation specs:** V2-001 for repository/release conventions,
  V2-004 for tenant transaction, idempotency, audit, migration-authority, and
  authority-allocation primitives, V2-026 for capability contracts, and V2-050
  for shared API/client generation only when a later accepted tranche reaches
  an API surface.
- **Forbidden foundation:** V2-048 flags, rollout APIs, SDKs, experiments, and
  kill switches are not Phase 1 dependencies.
- **Source authority:** V2-039 owns these three facts and their persistence.
  V2-068 alone owns quote/admission decisions and the commercial advisory-lock
  seam. V2-013 later owns operator mutation.

This tranche is not a pricing engine. It creates no coupon, promotion,
discount, campaign, membership, loyalty, referral, wallet, tip, handling-fee,
surge, hold, redemption, rules-DSL, personalized-price, or worker surface.

## 2. Accepted facts and invariants

One immutable revision is scoped by canonical `(tenant_id, store_id,
outlet_id)` and has a positive monotonically increasing `version`.

| Fact | Database type | Required invariant |
| --- | --- | --- |
| `minimum_order_subtotal_paise` | `BIGINT` | `> 0` |
| `delivery_fee_paise` | `BIGINT` | `>= 0` |
| `free_delivery_subtotal_threshold_paise` | `BIGINT` | `>= minimum_order_subtotal_paise` |

All values use the existing `catalog.Paise` (`int64`) foundation. No float,
decimal, currency conversion, rounding helper, or second money type is allowed.
Pickup applies zero delivery fee, but V2-068—not V2-039—owns that decision and
its quote/admission tests. A quote snapshots the applied revision version.

Until version 1 exists, the read seam fails closed with
`commercial_configuration_not_found`. There is no implicit default, seed, or
fallback to another outlet or tenant.

## 3. Repository evidence and dependency state

The planning owner indexed base commit
`56768a6d9f083856ebf7c8268f8af26c46a4cd1b` as codebase-memory project
`C-Users-Joel-.config-superpowers-worktrees-Zapna-v3-master-V2-039-commercial-config-plans`.
The graph contains 35,834 nodes and 127,350 edges.

Relevant accepted seams:

- `services/core/internal/catalog/types.go` owns `type Paise int64`.
- `services/core/internal/tenantscope/scope.go` owns canonical tenant/store/outlet
  scope validation.
- `services/core/internal/db/tenant_context.go` owns `db.WithTenant`.
- V2-071 demonstrates immutable version rows, forced RLS, outlet foreign keys,
  and real `NOBYPASSRLS` integration testing.
- V2-004 owns migration-authority allocation, but its current implementation is
  explicitly **forbidden** for this tranche until the V2-004 remediation is
  merged and freshly verified. In particular, no plan may rely on the current
  hard-coded integration migration baseline.
- No V2-013 implementation plan, branch, or worktree exists at this base.
- V2-068 planning and integration are unmerged. Its unmerged
  `202607200068_v2_068_order_root.sql` duplicates
  `commerce_configuration_revision`; it is evidence, never a dependency.

The exact migration filename reserved across the base, all local refs, and all
current worktrees is:

`services/core/migrations/202607230039_v2_039_commercial_configuration.sql`

No matching `202607230039` reservation was found. Re-run the reservation scan
immediately before creating the migration; any collision stops implementation.

## 4. Plan map

| Order | Plan | Owned paths | Merge condition |
| --- | --- | --- | --- |
| 1 | [Plan 01](V2-039-01-commercial-facts-and-fixture.md) | `internal/commercialconfig/{doc.go,facts.go,facts_test.go,fixture_test.go,testdata/**}` | RED/GREEN fact tests pass |
| 2 | [Plan 02](V2-039-02-commercial-facts-review.md) | Read-only review | No valid P0-P2 finding |
| 3 | [Plan 03](V2-039-03-commercial-persistence-and-rls.md) | reserved migration, schema contract/integration tests | V2-004 remediation merged; schema/RLS gates pass |
| 4 | [Plan 04](V2-039-04-commercial-persistence-review.md) | Read-only review | No valid P0-P2 finding |
| 5 | [Plan 05](V2-039-05-current-facts-reader.md) | `internal/commercialconfig/{reader.go,reader_test.go,reader_postgres.go,reader_postgres_test.go,reader_postgres_integration_test.go}` | Reader and isolation gates pass |
| 6 | [Plan 06](V2-039-06-current-facts-reader-review.md) | Read-only review | No valid P0-P2 finding |
| handoff | [Plan 07](V2-039-07-v2-068-quote-admission-integration.md) | amendment criteria for existing V2-068 Plans 05/06 and 09/10; no V2-039-owned edits | router Waves 2-4 plus collision audit |
| handoff | [Plan 08](V2-039-08-v2-068-integration-review.md) | review criteria routed into existing V2-068 Plans 06/10 | No valid P0-P2 finding |
| later | [Plan 09](V2-039-09-v2-013-mutation-adapter.md) | distinct `commercialconfig/operator_mutation*` files only | accepted V2-013 contract and merged V2-068 lock seam |
| later | [Plan 10](V2-039-10-v2-013-mutation-review.md) | Read-only review | No valid P0-P2 finding |

Plans 01/02, 03/04, and 05/06 are the only V2-039 implementation tranche.
Plans 07-10 are explicit later integration plans and must not be executed in
this tranche.

## 5. Merge and parallel execution order

```text
01 -> 02 -> 03 -> 04 -> 05 -> 06
                              |
                              +--> router Wave 3: amend/execute V2-068 05 -> 06
                                      |
                                      +--> router Wave 3: execute unchanged V2-068 07 -> 08
                                      |
                                      +--> router Wave 4: amend/execute V2-068 09 -> 10
                                              |
                                              +--> router Wave 7: V2-013 09 -> 10
```

Implementation plans are serialized because they share the package contract
and migration semantics. Each paired review starts only after its implementation
checkpoint is complete and verified. Within one review wave, distinct read-only
reviewers may inspect:

1. paise/domain constraints;
2. RLS, ACL, and tenant isolation;
3. concurrency, immutable versions, and lock order;
4. plan executability, source authority, and dependency boundaries.

At least one independent Luna reviewer in each paired review must explicitly
cover plan executability: exact files, prerequisites, RED/GREEN ordering,
commands, expected outcomes, rollback evidence, and checkpoint ownership.

Reviewers do not edit files. Findings must cite an exact plan/file/line,
reproduction or counterexample, severity, and minimal remedy. The planning owner
must reproduce or prove every P0-P2 finding before changing a plan. Every valid
P0-P2 repair triggers fresh affected gates and a fresh independent review.

## 6. Shared-file reservations

- Plan 01 exclusively owns `facts.go`, its unit tests, and the one shared JSON
  fixture.
- Plan 03 exclusively owns migration `202607230039` and schema tests.
- Plan 05 exclusively owns reader implementation and reader tests.
- Plan 07 is a handoff that tells the V2-068 owner how to amend its existing
  Plans 05/06 and 09/10. It owns no `orderroot` or V2-068 migration file.
- Plan 09 alone may later create `operator_mutation*`; it does not edit Plan 05
  reader files.
- No plan edits V2-013 files, HTTP routes, OpenAPI, generated clients, SQLC
  output, `cmd/api`, `main`, runtime registries, or shared runtime wiring.
- If another branch changes a reserved file, stop, inspect, and replan; never
  overwrite or revert it.

## 7. Failure, retry, rollback, and observability policy

- Invalid facts fail before a write and are also rejected by database checks.
- Missing or malformed current facts fail closed. No fallback or cross-scope
  read is allowed.
- V2-039 read operations do not retry database errors, `40001`, `40P01`,
  cancellation, or ambiguous outcomes. They propagate a stable typed cause.
- V2-013 mutations later use the V2-004 same-key replay boundary. They do not
  retry a transaction in-process.
- The V2-039 migration is expand-only. Its down section raises an exception;
  rollback is code disablement followed by a reviewed forward repair. Applied
  immutable facts are never destructively down-migrated.
- The tranche adds no high-cardinality metrics or raw fact-value logs. It uses
  the existing bounded RLS-denial telemetry. V2-068 later owns bounded
  quote/admission outcome metrics because it owns the decision.

## 8. Current planning-only verification

The planning change runs only:

```powershell
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:spec'
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:docs'
git diff --check
```

The two repository gates must execute through one `zapna-cloud-worker`
lifecycle, never locally. Stop the worker afterward and confirm `TERMINATED`.
Do not run Go, Docker, payment, orderroot, or repository-wide test suites for
this planning-only tranche.

## 9. Explicit blockers

- Plan 03 and every dependent plan are blocked until V2-004 migration-authority
  remediation is merged and verified.
- Plan 07 is blocked until V2-039 Plans 01-06 are merged and an applied-state
  audit proves how the unmerged V2-068 duplicate migration must be reconciled.
- Plan 09 is blocked until an accepted V2-013 plan and exact V2-026 operator
  capability contract exist, and the V2-068 commercial lock seam is merged.
- Independent Luna review is mandatory under repository policy. If a Luna model
  is unavailable, the plan set remains review-blocked; Terra or the planning
  owner must not substitute for Luna.
