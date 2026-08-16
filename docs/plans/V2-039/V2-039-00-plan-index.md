# V2-039 Phase 1 Commercial Configuration Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`, the technology skills named
> by the executing plan, and `verification-before-completion`.
>
> **Planning status:** complete implementation plan only. Nothing in this plan
> set is implemented or production ready by virtue of these documents.

**Goal:** Deliver the three outlet commercial configuration facts, their sole
V2-039-owned persistence and concurrency seam, a current-facts reader, and
bounded handoffs to the V2-068 quote/admission owner and V2-013 operator
adapter.

**Architecture:** `services/core/internal/commercialconfig` is the one deep
module. It reuses `catalog.Paise`, `tenantscope.Scope`, `db.WithTenant`, the
merged V2-004 migration authority, and forced-RLS patterns already present.
V2-068 consumes the module inside its own transaction; it owns no V2-039 table,
migration, query, insert, or lock implementation.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8, pgx v5, Goose v3, V2-004 forced RLS
and migration authority, Node.js 22.16.0, pnpm 10.12.1.

---

## 1. Authority and rebaseline

- **Current Plan 09-10 revalidation base:**
  `c15fcbcf394a1b346c7c696f1758027b16804220`.
- **Existing planning source only:**
  `23bcde6e3ce76e1c5745bf7043887fd696750e26`. Do not merge its stale branch.
- **Owning specification:**
  `docs/specs/V2-039-store-promotions-and-coupons.md`.
- **Coordinator authority:** `docs/plans/phase1-execution-program.md` at the
  current base.
- **Merged V2-004 authority:** accepted amendment SHA-256
  `76813de345a787e6637aa928b41aecd1d5efb933ed5e09c38b2dbf564dacee70`,
  authority contract `4ba7ab7c65322eaa1195d7ff984de044145df5ef`,
  reviewed source candidate
  `4849ad2d54fb1094d0088172fddad3ee500e560f`, review head
  `dc08ad27b8e0082734c80a9a25bf02dd788af540`, and merge commit
  `09cd8fb0b5edb095210bbb298fc48009676556cb`.
- **V2-068 boundary:** V2-068 is the sole cart, quote, Atomic Order Admission,
  and order-root transaction authority. It snapshots and consumes V2-039 facts.
- **V2-013 boundary:** V2-013 is a later HTTP/UI adapter. It does not own
  commercial facts, rows, version allocation, SQL, or locking.
- **Merged V2-013 transport provenance; exact-head review pending:** final plan head
  `31eb825faf163c6f9fde71f4e0086659195edfc5`, implementation head
  `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`, and merge
  `bc325934a95f8fba99ba58a052baaa89ad634535` are ancestors of the current
  revalidation base. No durable independent implementation-review verdict tied
  to that exact implementation head was found.
- **Merged V2-026 authorization provenance; exact-head review pending:** final
  Plan 24 head
  `b3198751ee7ac2e2f9cdbc21f5e5a14567bea455`, implementation head
  `43512fdb4632e5626d816bc160d1b76e28a61909`, and merge
  `5d305cc22ad0086953242a2d98e7c34e5b8353e3` are ancestors of the current
  revalidation base. No durable Plan 25 implementation/authority verdict tied
  to that exact implementation head was found.
- **Missing V2-026 target-source prerequisite:** the merged V2-026 action uses
  `TargetBindingResource`, but no accepted commercial-configuration target
  source defines its exact target identity and version semantics, including
  first activation with caller `expected_version = 0` when no row exists.
  Before Plan 09, a focused V2-026-owned plan must define and implement that
  contract, receive independent forensic and source-authority approval, merge,
  and record exact immutable plan, implementation, review, and merge SHAs.
  V2-039 must consume the resulting trusted authorization result; it must not
  invent the target source or binding.
- **Accepted V2-004 consumer provenance:** the repository idempotency
  consumer audit is final at
  `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4`, merged by
  `2649e64de9f0cadaf46c9d37383986eae3cda831`, and records
  `ACCEPTED_REPOSITORY_CONSUMER_CONTRACT`; both commits are ancestors of the
  current revalidation base.

The V2-039 specification phrase “V2-068-owned at runtime” means V2-068 owns the
runtime quote/admission decision. It does not transfer the facts, table,
migration, persistence, reader, writer, or commercial lock to V2-068. This
interpretation is required by the coordinator’s newer explicit ownership rule:
V2-039 alone owns the three facts and their persistence.

## 2. Scope and invariants

One immutable revision is scoped by canonical
`(tenant_id, store_id, outlet_id)` and has a positive monotonically increasing
`version`.

| Fact | Go/database representation | Invariant |
| --- | --- | --- |
| `minimum_order_subtotal_paise` | `catalog.Paise` / `BIGINT` | `> 0` |
| `delivery_fee_paise` | `catalog.Paise` / `BIGINT` | `>= 0` |
| `free_delivery_subtotal_threshold_paise` | `catalog.Paise` / `BIGINT` | `>= minimum_order_subtotal_paise` |

Additional invariants:

- all money remains signed integer paise; floats and conversions are forbidden;
- a current read returns the greatest `version` for the exact scope;
- no row means `commercial_configuration_not_found`; there is no default,
  seed, tenant/outlet fallback, cache, or stale read;
- prior revisions are immutable;
- one V2-039-owned transaction-scoped advisory lock serializes activation with
  V2-068 quote/admission reads for the exact scope;
- V2-068 owns minimum/fee/pickup calculations and persists the applied version;
  V2-039 contains no quote calculator.

This plan creates no coupon, promotion, discount, campaign, membership,
loyalty, referral, wallet, tip, handling fee, surge, personalized pricing,
hold, redemption, worker, public route, UI, or generated client.
It also creates no scheduled/future activation: accepted changes take effect
at their transaction’s database `statement_timestamp()`.

## 3. Foundation usage evidence

- Owning product/spec slice: V2-039 commercial configuration.
- API/runtime/RLS/idempotency/audit foundation: V2-004.
- Auth/capability/audit foundation: V2-026.
- OpenAPI/generated clients: V2-050, reserved for a later serialized contract
  lane and not edited by Plans 01–10.
- Release evidence/tooling: V2-001.
- Existing code extended: `catalog.Paise`, `tenantscope.Scope`,
  `db.WithTenant`, `db.Tx`, `testsupport/integrationdb`, and V2-071’s immutable
  version/forced-RLS patterns.
- Forbidden/deferred: V2-048 and every promotion/coupon surface.
- New foundation introduced: No.

Current implementation facts at the base:

- `services/core/internal/catalog/types.go` defines `type Paise int64`;
- `services/core/internal/tenantscope/scope.go` provides
  `Scope.CanonicalUUIDs`;
- `services/core/internal/db/tenant_context.go` provides `db.WithTenant`,
  `db.Beginner`, and `db.Tx`;
- `services/core/internal/testsupport/integrationdb/postgres.go` provides the
  dedicated authority-cluster fixture seam;
- merged Plans 01, 03, and 05 provide the `commercialconfig` facts,
  persistence/RLS, reader/lock package and
  `services/core/migrations/202607230039_v2_039_commercial_configuration.sql`;
- Plan 09 activation files and V2-039 `orderroot` integration remain absent;
- the V2-013 dashboard remains a scaffold with no V2-039 route/runtime
  integration. V2-026 capability provenance is merged but still awaits the
  exact-head review required below.

## 4. Exact ownership map

| Order | Plan | Owned implementation paths | Exit |
| --- | --- | --- | --- |
| 01 | [Commercial facts and fixture](V2-039-01-commercial-facts-and-fixture.md) | `services/core/internal/commercialconfig/{doc.go,facts.go,facts_test.go,fixture_test.go,testdata/**}` | focused facts checks pass |
| 02 | [Facts review](V2-039-02-commercial-facts-review.md) | read-only | no valid P0–P2 |
| 03 | [Persistence and RLS](V2-039-03-commercial-persistence-and-rls.md) | migration `202607230039`, V2-039 migration tests, and the minimal test-only `integrationdb.OpenMigratedHead` extension | authority-backed schema/RLS checks pass |
| 04 | [Persistence review](V2-039-04-commercial-persistence-review.md) | read-only | no valid P0–P2 |
| 05 | [Current reader and lock](V2-039-05-current-facts-reader.md) | `commercialconfig` reader/lock files plus the integration-tagged V2-039 consumer seeder | reader, lock, seed, isolation, failure checks pass |
| 06 | [Reader/lock review](V2-039-06-current-facts-reader-review.md) | read-only | no valid P0–P2 |
| 07 | [V2-068 handoff](V2-039-07-v2-068-quote-admission-integration.md) | no V2-039 code; requirements for the separately reconciled V2-068 plan owner | V2-068 removes duplicate ownership and consumes V2-039 |
| 08 | [V2-068 integration review](V2-039-08-v2-068-integration-review.md) | read-only criteria routed to V2-068 | no valid P0–P2 |
| 09 | [Operator activation command](V2-039-09-v2-013-mutation-adapter.md) | `commercialconfig/activation*` files only | freshly reviewed exact-head V2-013/V2-026 contracts and focused checks |
| 10 | [Activation review](V2-039-10-v2-013-mutation-review.md) | read-only | no valid P0–P2 |

Plans 01–06 and 09 own V2-039 implementation. Plans 07–08 are a mandatory
consumer handoff and review contract; they authorize no edit in this worktree
or in `docs/plans/V2-068/**`.

## 5. Exact execution order

```text
merged immutable implementation heads
  57ed21b0 (Plan 01)
  29999dea (Plan 03)
  3280e261 (Plan 05)
             |
             +-> fresh independent Plans 02/04/06 review evidence
                         |
fresh exact-head V2-013 Plan 01 and V2-026 Plans 24/25 reviews
                         |
focused V2-026 commercial-configuration target-source plan,
implementation, independent reviews, and merge
                         |
              accepted V2-004 consumer audit
                         |
                         +-> 09 -> 10 -> serialized V2-050 integration
                                              |
                                              +-> V2-013 Plan 02 adapter

07 -> 08 remains a separate V2-068 consumer lane after its own entry gates.
```

The three implementation heads above are merged, but no durable repository
artifact ties `APPROVE_PLAN_01`, `APPROVE_PLAN_03`, or `APPROVE_PLAN_05` to
those exact commits. The review-plan files contain verdict templates, not
historical verdict evidence. Before Plan 09 dispatch, run the independent
review surfaces already specified by Plans 02, 04, and 06 against the immutable
commits and record their fresh verdicts durably. Do not describe Plans 01-06 as
review-clean until that evidence exists.

The current user-directed order for this bounded lane is:

1. obtain fresh independent Plans 02/04/06 verdicts for the three immutable
   V2-039 implementation heads;
2. obtain fresh independent implementation and source-authority verdicts tied
   to exact V2-013 implementation head `fc09820c` and exact V2-026
   implementation head `43512fdb`; review V2-013 Plan 01 directly, and use
   V2-026 Plan 25's forensic and source-authority review surfaces;
3. execute a focused V2-026-owned prerequisite plan that defines and
   implements the commercial-configuration `TargetBindingResource` source,
   including exact target identity and version semantics for first activation
   with `expected_version = 0` and later versions; obtain independent forensic
   and source-authority approval and merge it;
4. record its exact immutable plan, implementation, review, and merge SHAs,
   then re-prove the exact V2-013, V2-026, and V2-004 merge/audit commits are
   ancestors of the Plan 09 execution base;
5. execute Plan 09 and then Plan 10;
6. only after Plan 10 is review-clean, start the serialized V2-050
   route/OpenAPI/generated-client/runtime integration;
7. implement the concrete V2-013 generated-client adapter afterward under its
   owning plan.

Plans 07-08 own a disjoint V2-068 consumer handoff and do not gate this
Plan 09-10 sequence. The committed plan index and
`V2-039-plan-09-10-current-revalidation.md` are the scheduling authority for
this bounded lane; do not use or edit the untracked dependency router.

## 6. Migration and lock reservations

Reserved migration:

`services/core/migrations/202607230039_v2_039_commercial_configuration.sql`

Immediately before Plan 03 implementation and again before merge:

- scan `git log --all`, every registered worktree, and the integration
  baseline for `202607230039` and the exact filename;
- audit persistent/shared/CI/staging/deployable Goose state;
- stop on any collision or evidence that these bytes were applied;
- never rewrite an applied migration; reserve a collision-free forward
  migration instead.

V2-039 owns the one lock implementation in
`commercialconfig.LockScope(context.Context, db.Tx, tenantscope.Scope)`.
It uses one transaction-scoped PostgreSQL advisory lock derived by a single
parameterized SQL expression from the canonical scope and a fixed V2-039
namespace seed. Callers never compute the key or issue lock SQL themselves.
Hash collision may serialize unrelated scopes but cannot violate correctness.
Do not add a database function, second lock, lock token, or caller-owned key.

V2-068 owns the complete global order of its transaction locks. Before it can
consume `LockScope`, its owning reconciliation must produce an accepted,
source-hashed V2-068 lock-order contract that places the V2-039 lock exactly
once and updates every producer/consumer path and concurrency test. This
V2-039 plan does not choose that placement or silently amend the current
V2-068 specification/program sequence.

## 7. Failure, retry, rollback, and observability

- Validate facts and canonical scope before writes; database checks repeat the
  money/version invariants.
- Missing/corrupt/cross-scope current facts fail closed.
- V2-039 does not retry `40001`, `40P01`, cancellation, connection failure, or
  ambiguous commit in process. The owning V2-004 idempotency boundary and
  same-key replay handle externally retried mutations.
- The migration is expand-only. Its Goose down section raises and preserves
  immutable rows. Rollback disables consumers/mutation entry points and uses a
  reviewed forward repair.
- No logs, metrics, errors, or audit payloads contain tenant/outlet IDs,
  idempotency keys, or paise values. Reuse bounded existing dependency,
  authorization, conflict, and transaction outcome categories.
- V2-068 owns quote/admission outcome telemetry; V2-013 owns adapter-level
  visibility, not commercial persistence telemetry.

## 8. Shared and forbidden files

No Plan 01–10 edits:

- `docs/plans/V2-068/**`;
- V2-068 production files or migrations;
- V2-013 dashboard files;
- `services/core/internal/api/**`, `services/core/internal/httpserver/**`,
  `services/core/cmd/core/**`, shared runtime/job/observability registries;
- shared SQLC sources/output;
- OpenAPI, compatibility baselines, generated clients/manifests;
- V2-048 code or plans; or
- repository-wide release/readiness evidence.

Plan 03 may make the explicitly reserved, test-only extension from
`integrationdb.OpenMigrated` to `integrationdb.OpenMigratedHead`, implemented
as one mode of the existing private allocator and existing
`databasemigrate.Up` runner. It must preserve every current bounded caller and
must not change roles, credentials, cutover, evidence, AST gates, or migration
authority. If that minimal reuse is not possible, Plan 03 is blocked pending an
independently reviewed V2-004-owned fixture extension; a private bypass fixture
is forbidden.

## 9. Review protocol

Every implementation plan has an independent paired review. Reviewers are
read-only and receive the spec, this index, the executing plan, current base
and dependency SHAs, scoped diff, and fresh verification ledger.

- Luna covers plan executability, PostgreSQL/RLS/ACLs, concurrency, failure
  paths, retry, rollback, tests, and evidence.
- Terra covers specification/source authority, architecture, module depth,
  ownership, dependency direction, V2-068/V2-013 boundaries, and adjudication.
- Findings include severity, exact file/line, failure class, invariant,
  reproduction or direct proof, and minimum correction.
- The owner reproduces or proves each proposed P0–P2 before repair.
- Every valid P0–P2 triggers the smallest repair, affected focused gates, and
  a fresh independent review of the repaired surface.
- P3 or stylistic preference does not block unless it proves an executable
  defect.

Plan-only work is never given a production-readiness approval. The plan-set
verdict is `APPROVE_PLAN_SET` or `BLOCK_PLAN_SET`; production remains
`BLOCK_NOT_PRODUCTION_READY`.

## 10. Planning-only verification

For this rebaseline, run exactly:

```powershell
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:spec'
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:docs'
git diff --check
```

The pnpm gates run only through the one task-owned `zapna-cloud-worker`
lifecycle. Do not run Go, Docker, database, orderroot, payment, or full
repository suites for this planning-only change. Stop the worker in success
and failure paths and prove final status `TERMINATED`.

Before the local check, stage only `docs/plans/V2-039/**` so newly created plan
files are included, then also run `git diff --cached --check`. An unstaged or
untracked-only `git diff --check` is not complete evidence.

No plan-set approval is valid until both worker-owned `repo:spec` and
`repo:docs` exits, worker `TERMINATED` evidence, and staged
`git diff --cached --check` evidence are recorded.

## 11. Known future blockers

- Plan 03 implementation must re-prove the migration ID and authoritative
  applied state immediately before editing and merge.
- Plan 07 cannot execute until V2-068’s divergent Plans 01–04 are reconciled,
  the complete stale V2-068 migration history (including
  `202607200068_v2_068_order_root.sql`) has an authoritative environment
  disposition, every duplicate V2-039 table, migration, persistence, query,
  and lock statement is removed or forward repaired, and an accepted
  source-hashed V2-068 contract places `LockScope` in the global lock order.
- Plan 07 also requires the accepted V2-004 atomic idempotency follow-up for
  safe restart, prepared commit, digest handling, and success/rollback replay.
  Before execution and again before merge, record the exact V2-068 and V2-004
  authority-contract, accepted-source, review-head, and merge SHAs, then prove
  each required merge with
  `git merge-base --is-ancestor <dependency-merge-sha> HEAD`.
- Plan 09's V2-013 transport, V2-026 capability/authorization, and V2-004
  idempotency prerequisites are recorded above as merged ancestors. Re-run the
  ancestor checks against the actual Plan 09 execution base and before merge.
  Plan 09 remains blocked until fresh independent Plans 02/04/06 verdicts are
  durably tied to immutable implementation commits `57ed21b0`, `29999dea`,
  and `3280e261`; a fresh independent V2-013 implementation verdict is tied to
  `fc09820c`; and fresh V2-026 Plan 25 forensic and source-authority verdicts
  are tied to `43512fdb`. Merged ancestry is not implementation acceptance.
  Plan 09 also remains blocked until a focused V2-026-owned
  commercial-configuration `TargetBindingResource` source contract and
  implementation define exact target identity/version semantics, including
  the no-current-row `expected_version = 0` case, are independently approved,
  merged, and recorded by exact immutable SHAs. Plan 09 must not invent or
  widen that prerequisite contract.
- Plan 10 follows Plan 09 immediately. The serialized V2-050 contract/runtime
  lane must wait for Plan 10's review-clean verdict; a concrete generated
  V2-013 adapter is not a Plan 09 or Plan 10 prerequisite.
- Public routes, OpenAPI/generated clients, runtime composition, trusted
  staging, rollback drills, and whole-system readiness are later
  `future_full_spec_gate` or `inherited_global` work.
