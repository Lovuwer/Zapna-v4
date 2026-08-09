# V2-039 Phase 1 Commercial Configuration Plan Index

> **For executing agents:** use `executing-plans` or
> `subagent-driven-development`, `using-git-worktrees`, `ponytail` at `full`,
> `codebase-design`, the technology/security skills named by the executing
> plan, and `verification-before-completion`.
>
> **Planning status:** implementation plan only. These documents do not make
> Plan 09 implemented, reviewed, wired, or production ready.

**Goal:** Deliver the three outlet commercial-configuration facts, their sole
V2-039 persistence/concurrency seam, a current-facts reader, the concrete
V2-026 target-facts source, append-only activation, and bounded handoffs to
V2-068, V2-050, and V2-013.

**Architecture:** `services/core/internal/commercialconfig` is the one deep
module. It reuses `catalog.Paise`, `tenantscope.Scope`, `db.WithTenant`, the
accepted V2-004 transaction/idempotency authority, and forced-RLS patterns.
V2-026 owns authorization and sealed target binding. V2-050 later owns runtime
composition. V2-013 remains transport-only.

**Tech stack:** Go 1.26.4, PostgreSQL 16.8, pgx v5, Goose v3, Node.js
22.16.0, and pnpm 10.12.1.

---

## 1. Authority and current rebaseline

- **Revalidation base:**
  `9856281cb5188a2b932171893f9e6dd9feb0fefb`.
- **Owning specification:**
  `docs/specs/V2-039-store-promotions-and-coupons.md`.
- **Coordinator authority:** `docs/plans/phase1-execution-program.md` at the
  revalidation base.
- **Foundation usage authority:**
  `docs/agent-guides/v2-foundation-spec-usage.md`.
- **Model/review authority:** `pnpm repo:context` using
  `tools/repo-layout/config/agent-routing.v1.json`.
- **Current accepted V2-004 amendment SHA-256:**
  `74e8da854006e5afa111c6801192471ebf4ffcc9c1d92515982ed17130bb0f4d`.
- **V2-004 idempotency audit:** review head
  `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4` and merge
  `2649e64de9f0cadaf46c9d37383986eae3cda831`; both are ancestors of the
  revalidation base.
- **V2-013 thin transport:** plan
  `31eb825faf163c6f9fde71f4e0086659195edfc5`, implementation
  `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`, and reviewed merge
  `bc325934a95f8fba99ba58a052baaa89ad634535`; all are ancestors.
- **V2-026 commercial target-binding planning:** Plans 26-27 planning merge
  `3c3e119b706ea23b65518d1a460709d998fa313f` is an ancestor. At this base,
  its production implementation and approving Plan 27 review merge do not
  exist. Plan 09 cannot execute until that reviewed implementation merge is
  supplied and proven ancestral.
- **V2-068 boundary:** V2-068 is the sole cart, quote, Atomic Order Admission,
  and order-root transaction authority. It snapshots and consumes V2-039
  facts but owns no V2-039 table, migration, query, insert, or lock.
- **V2-050 boundary:** V2-050 alone later composes the V2-039 Postgres facts
  source into the V2-026 resource-target mux and owns route/OpenAPI/generated
  client/runtime wiring.
- **V2-013 boundary:** V2-013 owns only its accepted thin typed UI
  transport/port and, after V2-050 generation, a concrete generated-client
  adapter. It owns no capability, SQL, transaction, target source,
  idempotency, version allocation, or runtime composition.

The V2-039 phrase "V2-068-owned at runtime" means V2-068 owns the runtime
quote/admission decision. It does not transfer ownership of commercial facts,
tables, migrations, readers, writers, or locks.

## 2. Scope and invariants

One immutable revision is scoped by canonical
`(tenant_id, store_id, outlet_id)` and has a positive, monotonically
increasing signed `BIGINT` version.

| Fact | Go/database representation | Invariant |
| --- | --- | --- |
| `minimum_order_subtotal_paise` | `catalog.Paise` / `BIGINT` | `> 0` |
| `delivery_fee_paise` | `catalog.Paise` / `BIGINT` | `>= 0` |
| `free_delivery_subtotal_threshold_paise` | `catalog.Paise` / `BIGINT` | `>= minimum_order_subtotal_paise` |

Additional invariants:

- money remains signed integer paise; floats and conversions are forbidden;
- a current read returns the greatest version for the exact full scope;
- the quote/admission reader's no-row result remains
  `commercial_configuration_not_found`;
- the V2-026 target-facts source separately distinguishes an absent outlet
  from an existing outlet with no revision/version zero;
- prior revisions are immutable;
- one V2-039 transaction-scoped advisory lock serializes activation with
  V2-068 quote/admission reads for the exact scope;
- authorization binds tenant/store/outlet, actor, action/capability, target
  hash, and expected version before idempotency/database access;
- the activation transaction calls V2-004 `BeginTx` before any V2-039
  lock/read/write and completes audit plus stored response atomically; and
- V2-068 owns minimum/fee/pickup calculations and persists the applied version;
  V2-039 contains no quote calculator.

This plan creates no coupon, promotion, discount, campaign, membership,
loyalty, referral, wallet, tip, handling fee, surge, personalized pricing,
hold, redemption, worker, public route, UI, or generated client. It creates no
scheduled/future activation; accepted changes use database
`statement_timestamp()`.

## 3. Foundation and implementation evidence

- Product owner: V2-039 commercial configuration.
- Migration/RLS/transaction/idempotency/audit foundation: V2-004.
- Auth/capability/step-up/target binding: V2-026.
- OpenAPI/generated clients/runtime composition: V2-050, outside Plans 01-10.
- Release evidence/tooling: V2-001.
- Deferred/forbidden dependency: V2-048.
- Existing code extended: `catalog.Paise`, `tenantscope.Scope`,
  `db.WithTenant`, `db.Tx`, `testsupport/integrationdb`, and the accepted
  immutable revision/forced-RLS patterns.
- New foundation introduced: No.

Current implementation facts at the revalidation base:

- Plan 01 facts code is present through
  `57ed21b0894ed96b97bf1e3ad332dd1044c5afa6`;
- Plan 03 migration/RLS code is present through
  `29999dea23bce220da00c1b60ebdd05f310ed93c`;
- Plan 05 reader/lock code is present through
  `3280e261131257b0e436a6c62aea4bd5f9b6079f`;
- all three commits are ancestors of the revalidation base;
- the V2-039 step-up target-source and activation files do not exist; and
- the V2-026 Plan 26 production files named by its plan do not exist, so its
  reviewed implementation dependency is still unsatisfied.

## 4. Exact ownership map

| Order | Plan | Owned implementation paths | Exit |
| --- | --- | --- | --- |
| 01 | [Commercial facts and fixture](V2-039-01-commercial-facts-and-fixture.md) | `services/core/internal/commercialconfig/{doc.go,facts.go,facts_test.go,fixture_test.go,testdata/**}` | focused facts checks pass |
| 02 | [Facts review](V2-039-02-commercial-facts-review.md) | read-only | no valid P0-P2 |
| 03 | [Persistence and RLS](V2-039-03-commercial-persistence-and-rls.md) | migration `202607230039`, V2-039 migration tests, and the minimal test-only `integrationdb.OpenMigratedHead` extension | authority-backed schema/RLS checks pass |
| 04 | [Persistence review](V2-039-04-commercial-persistence-review.md) | read-only | no valid P0-P2 |
| 05 | [Current reader and lock](V2-039-05-current-facts-reader.md) | `commercialconfig` reader/lock files plus the integration-tagged V2-039 consumer seeder | reader, lock, isolation, and failure checks pass |
| 06 | [Reader/lock review](V2-039-06-current-facts-reader-review.md) | read-only | no valid P0-P2 |
| 07 | [V2-068 handoff](V2-039-07-v2-068-quote-admission-integration.md) | no V2-039 code; requirements for the separately reconciled V2-068 owner | V2-068 consumes rather than duplicates V2-039 |
| 08 | [V2-068 integration review](V2-039-08-v2-068-integration-review.md) | read-only criteria routed to V2-068 | no valid P0-P2 |
| 09 | [Authorized activation](V2-039-09-v2-013-mutation-adapter.md) | eight new source/activation files plus four bounded reader amendments enumerated below | reviewed V2-026 dependency is ancestral and focused checks pass |
| 10 | [Activation review](V2-039-10-v2-013-mutation-review.md) | read-only, sole independent Luna-max verdict | `APPROVE_PLAN_09` |

Plan 09 creates exactly:

- `services/core/internal/commercialconfig/step_up_target_source.go`
- `services/core/internal/commercialconfig/step_up_target_source_test.go`
- `services/core/internal/commercialconfig/step_up_target_source_integration_test.go`
- `services/core/internal/commercialconfig/activation.go`
- `services/core/internal/commercialconfig/activation_test.go`
- `services/core/internal/commercialconfig/activation_postgres.go`
- `services/core/internal/commercialconfig/activation_postgres_test.go`
- `services/core/internal/commercialconfig/activation_postgres_integration_test.go`

It may make only bounded query/validation/test amendments to:

- `services/core/internal/commercialconfig/reader.go`
- `services/core/internal/commercialconfig/reader_postgres.go`
- `services/core/internal/commercialconfig/reader_postgres_test.go`
- `services/core/internal/commercialconfig/reader_postgres_integration_test.go`

Plans 07-08 authorize no V2-039 edit. Plan 09 authorizes no V2-013, V2-026,
V2-050, route, OpenAPI, generated-client, runtime, migration, or shared SQLC
edit.

## 5. Exact execution and merge order

```text
01 -> 02 -> 03 -> 04 -> 05 -> 06
                         |
                         +-> 07 -> 08  (inside the separately reconciled V2-068 lane)

Plans 09-10 revalidation merge
  -> V2-026 Plan 26 implementation
  -> V2-026 Plan 27 sole Luna-max approval and reviewed merge
  -> prove reviewed V2-026 merge is an ancestor
  -> V2-039 Plan 09
  -> V2-039 Plan 10 sole Luna-max approval and reviewed merge
  -> serialized V2-050 composition/generation
  -> V2-013 concrete generated-client adapter and its independent review
```

The Plans 09-10 revalidation must merge first because V2-026 Plan 26 requires
its exact source ownership and consumer proof to be accepted. Conversely,
Plan 09 requires Plan 26 implementation plus Plan 27 approving review to be
merged and ancestral. The planning-only V2-026 merge does not satisfy that
second gate.

## 6. Plan 09 frozen contracts

### V2-026 target source

V2-039 implements:

```go
func NewPostgresStepUpTargetFactsSource(
	database db.Beginner,
) authstepup.CommercialConfigurationTargetFactsSource
```

The one exact-scope query lives in `commercialconfig`, enters
`db.WithTenant`, distinguishes outlet-absent from
outlet-existing/revision-absent, returns the greatest revision, checks complete
tenant/store/outlet equality, scans version into signed `int64`, and converts
only a non-negative value to `uint64`. Signed corruption, NULL/type/range,
scan/query, scope mismatch, cancellation, timeout, and database errors fail
safely.

Migrated-head integration evidence must exercise the production
application/runtime login and record session/current identity, superuser/
bypass flags, role membership, owners, exact relation privileges,
RLS/FORCE-RLS, and exact tenant-policy shape for every queried relation.
Owner/migrator/admin or skipped execution blocks approval. Plan 09 cannot
widen ACLs or weaken RLS to make its query pass.

### Sealed activation and V2-004 order

`ActivationService.Activate` accepts the V2-026 sealed
`ProtectedResourceRouteAuthorization` plus the exact Plan 09 command. Before
hash/idempotency/database work it validates the snapshot, candidate facts,
safe version range, action/capability, tenant-member actor, complete scope,
recomputed target type/ID, target hash, expected version, paise facts,
idempotency key, and UUID request ID.

It binds store/outlet, expected version, three paise facts, actor, tenant,
operation `activateCommercialConfiguration`, scope
`commercial.configuration.activate.v1`, and the verified target hash through
the accepted V2-004 `CanonicalRequestHash` mapping. Raw tokens, idempotency
keys, and correlation-only IDs are not authority.

The exact stateful order is:

```text
sealed preflight
  -> CanonicalRequestHash
  -> db.WithTenant
  -> PostgresStore.BeginTx
       -> key reuse/in progress: safe conflict/audit, no product SQL
       -> replay/terminal replay: LoadStoredReplayTx, no product SQL
       -> started: LockScope -> current read -> version compare -> insert
                   -> canonical audit -> CompleteStoredResponseTx
  -> commit
```

Completion uses `AttemptID: begin.Record.RequestID`. Any unknown begin outcome
or failure rolls back/fails closed. Guard-before-idempotency means each attempt
requires fresh proof; an already consumed token never reaches `BeginTx`, while
fresh proof for an identical verified request may replay.

## 7. Migration and lock reservations

Reserved migration:

`services/core/migrations/202607230039_v2_039_commercial_configuration.sql`

Immediately before any migration work and merge, recheck all histories,
worktrees, and applied Goose state for the ID and exact filename. Never rewrite
applied migration bytes; use a collision-free reviewed forward migration.

V2-039 owns one lock implementation:
`commercialconfig.LockScope(context.Context, db.Tx, tenantscope.Scope)`. It
uses one transaction-scoped PostgreSQL advisory lock derived through one
parameterized expression from canonical scope and a fixed V2-039 namespace.
Callers never compute the key or issue lock SQL. V2-068 owns placement in the
complete order-root lock order.

## 8. Failure, retry, rollback, and privacy

- Validate facts and canonical scope before writes; database constraints repeat
  money/version invariants.
- Missing, corrupt, cross-scope, forged, or unavailable authority fails closed.
- V2-039 does not retry serialization failure, deadlock, cancellation,
  connection failure, or ambiguous commit in process.
- Prior revisions remain immutable; there is no update/upsert/delete path.
- Audit and stored-response completion share the mutation transaction.
- Rollback disables consumers/entry points and uses reviewed forward repair;
  destructive down migration is forbidden.
- Logs, metrics, errors, audit, and evidence omit step-up tokens, idempotency
  keys, DSNs, raw tenant/store/outlet IDs, row bodies, and unnecessary paise
  values.

## 9. Shared and forbidden files

Plans 01-10 do not edit:

- `docs/plans/V2-068/**` or V2-068 production/migration files;
- V2-013 dashboard/adapter files;
- V2-026 authstepup production/test files;
- V2-050 route/OpenAPI/generated-client/runtime files;
- `services/core/internal/api/**`, `services/core/internal/httpserver/**`,
  `services/core/cmd/core/**`, or shared runtime/job/observability registries;
- shared SQLC sources/output;
- V2-048 code/plans; or
- repository-wide release/readiness evidence.

Plan 03's already accepted test-only `OpenMigratedHead` extension remains the
sole authority-cluster fixture seam. Plan 09 reuses it; no private bypass or
synthetic privileged fixture is allowed.

## 10. Review protocol

Accepted prior reviews remain historical evidence. For this Plans 09-10
revalidation and for Plan 10, use exactly one independent
`gpt-5.6-luna` reviewer at reasoning effort `max`.

- The reviewer is read-only and receives the governing sources, current base,
  exact dependency SHAs, scoped diff, and fresh verification ledger.
- Findings include severity, exact file/line, failure class, invariant,
  reproduction/direct proof, and minimum correction.
- The owner reproduces or proves every proposed P0-P2 before repair.
- A valid P0-P2 triggers the smallest repair, affected focused gates, and a
  fresh verdict from the same sole reviewer.
- P3/style does not block unless it proves an executable defect.

Plan-only work returns `APPROVE_PLAN_SET` or `BLOCK_PLAN_SET`. Plan 10 returns
`APPROVE_PLAN_09` or `BLOCK_PLAN_09`. Neither is production-readiness
approval.

## 11. Planning-only revalidation

This current revalidation edits only the four named V2-039 planning documents.
V2-035 owns the shared cloud-worker lifecycle, so this docs-only repair runs no
worker, Go, database, Docker, pnpm, staging, or full-repository command. Fresh
evidence is limited to:

1. an exact four-file consistency scan for required contracts and paths;
2. a stale-reviewer-routing scan;
3. a production-placeholder scan;
4. `git diff --check` scoped to the four documents; and
5. an exact scoped changed-file comparison.

The exact commands, exits, and summaries are recorded in
`V2-039-plan-09-10-current-revalidation.md`.

## 12. Current and future blockers

- **Current Plan 09 blocker:** the base has only V2-026 Plans 26-27 planning
  merge `3c3e119b706ea23b65518d1a460709d998fa313f`. Its implementation plus
  approving Plan 27 review merge is absent. Plan 09 stays
  `BLOCKED_PREREQUISITE` until the coordinator supplies that exact reviewed
  merge and ancestor proof succeeds.
- Plan 09 runtime tests must satisfy the accepted non-owner application
  identity and exact ACL/RLS proof. A relation-ownership mismatch requires an
  accepted authority-owner repair, not an ACL/RLS workaround in Plan 09.
- Plan 07 remains blocked on the separately accepted V2-068 ownership,
  migration-history, global lock-order, and atomic order-root reconciliation.
- V2-050 runtime wiring remains blocked until reviewed V2-026 Plan 26/27 and
  reviewed V2-039 Plan 09/10 merges are both ancestors.
- Public route, OpenAPI/generated clients, runtime composition, staging,
  rollback drills, and whole-system readiness remain outside this plan set.

`PRODUCTION_READINESS: BLOCK_NOT_PRODUCTION_READY`

## 13. Appended current-facts read compatibility plan

[V2-039 Plan 11](V2-039-11-current-commercial-facts-public-read-handoff.md)
is the append-only correction for the missing operator read. It freezes
`GET /v1/operator/commercial-configuration`, operation
`getCurrentCommercialConfiguration`, the configured/version-zero response,
and the V2-050 handoff without rewriting Plans 01-10.

Plan 11 requires reviewed V2-026 Plan 28. V2-039 Plan 11 and the independently
ordered V2-025 Plan 07 then precede V2-013 Plan 04; all three product/consumer
contracts must merge before serialized V2-050 registers or generates the read.
